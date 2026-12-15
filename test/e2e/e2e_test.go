//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

type printerStatus struct {
	Status          string  `json:"status"`
	ActivePrintFile *string `json:"activePrintFile"`
	Progress        float64 `json:"progress"`
}

type env struct {
	baseURL string
	status  chan printerStatus
}

var shared *env

// TestMain builds the Go3D image once and shares the containers between tests, because an image build takes about a minute.
func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()
	e, cleanup, err := startEnv(ctx)
	if err != nil {
		log.Printf("e2e environment unavailable, tests will be skipped: %v", err)
	}
	shared = e

	code := m.Run()
	if cleanup != nil {
		cleanup()
	}
	os.Exit(code)
}

func requireEnv(t *testing.T) *env {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}
	if shared == nil {
		t.Skip("docker e2e environment unavailable")
	}
	return shared
}

// startEnv builds the Go3D image from the repository Dockerfile and runs it next to a NATS container.
func startEnv(ctx context.Context) (*env, func(), error) {
	var cleanups []func()
	cleanup := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}
	fail := func(err error) (*env, func(), error) {
		cleanup()
		return nil, nil, err
	}

	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		return fail(err)
	}
	if err := provider.Health(ctx); err != nil {
		return fail(err)
	}

	net, err := network.New(ctx)
	if err != nil {
		return fail(err)
	}
	cleanups = append(cleanups, func() { _ = net.Remove(ctx) })

	natsC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:          "nats:2.15.3",
			ExposedPorts:   []string{"4222/tcp"},
			Networks:       []string{net.Name},
			NetworkAliases: map[string][]string{net.Name: {"nats"}},
			WaitingFor:     wait.ForLog("Server is ready"),
		},
		Started: true,
	})
	if natsC != nil {
		cleanups = append(cleanups, func() { _ = natsC.Terminate(ctx) })
	}
	if err != nil {
		return fail(err)
	}

	apiC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			FromDockerfile: testcontainers.FromDockerfile{
				Context:    "../..",
				Dockerfile: "Dockerfile",
			},
			ExposedPorts: []string{"8080/tcp"},
			Env:          map[string]string{"NATS_URL": "nats://nats:4222"},
			Networks:     []string{net.Name},
			WaitingFor: wait.ForHTTP("/api/health").
				WithPort("8080/tcp").
				WithStartupTimeout(3 * time.Minute),
		},
		Started: true,
	})
	if apiC != nil {
		cleanups = append(cleanups, func() { _ = apiC.Terminate(ctx) })
	}
	if err != nil {
		return fail(err)
	}

	natsEndpoint, err := natsC.PortEndpoint(ctx, "4222/tcp", "nats")
	if err != nil {
		return fail(err)
	}
	apiEndpoint, err := apiC.PortEndpoint(ctx, "8080/tcp", "http")
	if err != nil {
		return fail(err)
	}

	nc, err := nats.Connect(natsEndpoint)
	if err != nil {
		return fail(err)
	}
	cleanups = append(cleanups, nc.Close)

	statuses := make(chan printerStatus, 256)
	if _, err := nc.Subscribe("printer.status", func(m *nats.Msg) {
		var s printerStatus
		if json.Unmarshal(m.Data, &s) == nil {
			select {
			case statuses <- s:
			default:
			}
		}
	}); err != nil {
		return fail(err)
	}

	return &env{baseURL: apiEndpoint, status: statuses}, cleanup, nil
}
func (e *env) post(t *testing.T, path string) int {
	t.Helper()
	res, err := http.Post(e.baseURL+path, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func (e *env) upload(t *testing.T, filename, content string) int {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte(content))
	_ = w.Close()

	res, err := http.Post(e.baseURL+"/api/print-file/upload", w.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

// waitForStatus consumes published status messages until one has the wanted status.
func (e *env) waitForStatus(t *testing.T, want string) printerStatus {
	t.Helper()
	timeout := time.After(30 * time.Second)
	for {
		select {
		case s := <-e.status:
			if s.Status == want {
				return s
			}
		case <-timeout:
			t.Fatalf("timed out waiting for printer status %q", want)
		}
	}
}

func TestPublishesOperationalStatusPeriodically(t *testing.T) {
	e := requireEnv(t)

	s := e.waitForStatus(t, "operational")
	if s.ActivePrintFile != nil {
		t.Fatalf("expected no active file, got %q", *s.ActivePrintFile)
	}
}

func TestPrintControlFlowIsReflectedOverNATS(t *testing.T) {
	e := requireEnv(t)
	e.waitForStatus(t, "operational")

	if code := e.upload(t, "benchy.gcode", "G28\nG1 X100000 F600\n"); code != http.StatusCreated {
		t.Fatalf("upload status = %d", code)
	}
	if code := e.upload(t, "other.gcode", "G28\n"); code != http.StatusConflict {
		t.Fatalf("second upload status = %d, want 409", code)
	}

	printing := e.waitForStatus(t, "printing")
	if printing.ActivePrintFile == nil {
		t.Fatal("printing status must carry the active file")
	}

	if code := e.post(t, "/api/print-control/pause"); code != http.StatusOK {
		t.Fatalf("pause status = %d", code)
	}
	e.waitForStatus(t, "paused")

	if code := e.post(t, "/api/print-control/resume"); code != http.StatusOK {
		t.Fatalf("resume status = %d", code)
	}
	e.waitForStatus(t, "printing")

	if code := e.post(t, "/api/print-control/cancel"); code != http.StatusOK {
		t.Fatalf("cancel status = %d", code)
	}
	e.waitForStatus(t, "canceled")
}
