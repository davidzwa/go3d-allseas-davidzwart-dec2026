//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	apihttp "go3d/adapters/http"
	"go3d/internal/application/commands"
	"go3d/internal/domain"
	"go3d/internal/infrastructure/events"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type fixture struct {
	server     *httptest.Server
	printer    *domain.Printer
	dispatched []string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	// Uploads are written relative to the working directory.
	t.Chdir(t.TempDir())

	f := &fixture{printer: domain.NewPrinter()}
	d := events.NewDispatcher()
	for _, name := range []string{"PrintStarted", "PrintPaused", "PrintResumed", "PrintCanceled"} {
		d.Register(name, func(context.Context, any) error {
			f.dispatched = append(f.dispatched, name)
			return nil
		})
	}

	router := apihttp.NewRouter(
		apihttp.NewPrintFileHandler(commands.NewUploadPrintCommand(f.printer, d)),
		apihttp.NewPrintControlHandler(
			commands.NewCancelPrintCommand(f.printer, d),
			commands.NewPausePrintCommand(f.printer, d),
			commands.NewResumePrintCommand(f.printer, d),
		),
	)
	f.server = httptest.NewServer(router)
	t.Cleanup(f.server.Close)
	return f
}

func (f *fixture) post(t *testing.T, path string) *http.Response {
	t.Helper()
	res, err := http.Post(f.server.URL+path, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func (f *fixture) upload(t *testing.T, field, filename, content string) *http.Response {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile(field, filename)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte(content))
	_ = w.Close()

	res, err := http.Post(f.server.URL+"/api/print-file/upload", w.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func TestHealth(t *testing.T) {
	f := newFixture(t)

	res, err := http.Get(f.server.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || string(b) != "OK" {
		t.Fatalf("got %d %q", res.StatusCode, b)
	}
}

func TestUploadStartsPrint(t *testing.T) {
	f := newFixture(t)

	res := f.upload(t, "file", "benchy.gcode", "G28\nG1 X10\n")
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d", res.StatusCode)
	}

	var body struct {
		Message  string `json:"message"`
		Filename string `json:"filename"`
		Size     int64  `json:"size"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Size != int64(len("G28\nG1 X10\n")) || !strings.HasSuffix(body.Filename, ".gcode") {
		t.Fatalf("unexpected body %+v", body)
	}
	if f.printer.Status() != domain.PrinterStatusPrinting {
		t.Fatalf("printer status = %q", f.printer.Status())
	}
	if _, err := os.Stat("files/uploads/" + body.Filename); err != nil {
		t.Fatalf("uploaded file missing: %v", err)
	}
	if len(f.dispatched) != 1 || f.dispatched[0] != "PrintStarted" {
		t.Fatalf("dispatched = %v", f.dispatched)
	}
}

func TestUploadRejectsMissingFileField(t *testing.T) {
	f := newFixture(t)

	res := f.upload(t, "wrong", "a.gcode", "G28")
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", res.StatusCode)
	}
	if f.printer.Status() != domain.PrinterStatusOperational {
		t.Fatal("printer must stay operational")
	}
}

func TestUploadRequiresGcodeExtension(t *testing.T) {
	for _, filename := range []string{"print.txt", "print", "print.gcode.txt"} {
		t.Run(filename, func(t *testing.T) {
			f := newFixture(t)

			res := f.upload(t, "file", filename, "G28")
			if res.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", res.StatusCode)
			}
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), "Only .gcode files are supported") {
				t.Fatalf("unexpected error: %q", body)
			}
			if f.printer.Status() != domain.PrinterStatusOperational || len(f.dispatched) != 0 {
				t.Fatal("invalid upload must not start a print or dispatch events")
			}
			if _, err := os.Stat("files/uploads"); !os.IsNotExist(err) {
				t.Fatalf("invalid upload should not create upload directory: %v", err)
			}
		})
	}
}

func TestUploadAcceptsUppercaseGcodeExtension(t *testing.T) {
	f := newFixture(t)

	res := f.upload(t, "file", "print.GCODE", "G28")
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", res.StatusCode)
	}
	if f.printer.Status() != domain.PrinterStatusPrinting {
		t.Fatalf("printer status = %q, want printing", f.printer.Status())
	}
}

func TestUploadRejectsNonMultipart(t *testing.T) {
	f := newFixture(t)

	res := f.post(t, "/api/print-file/upload")
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", res.StatusCode)
	}
}

func TestUploadConflictsWhenBusy(t *testing.T) {
	f := newFixture(t)

	if res := f.upload(t, "file", "a.gcode", "G28"); res.StatusCode != http.StatusCreated {
		t.Fatalf("first upload status = %d", res.StatusCode)
	}
	if res := f.upload(t, "file", "b.gcode", "G28"); res.StatusCode != http.StatusConflict {
		t.Fatalf("second upload status = %d, want 409", res.StatusCode)
	}
}

func TestPrintControlFlow(t *testing.T) {
	f := newFixture(t)

	for _, p := range []string{"pause", "resume", "cancel"} {
		if res := f.post(t, "/api/print-control/"+p); res.StatusCode != http.StatusConflict {
			t.Fatalf("%s while idle: status = %d, want 409", p, res.StatusCode)
		}
	}

	f.upload(t, "file", "a.gcode", "G28")

	steps := []struct {
		path string
		want domain.PrinterStatus
	}{
		{"pause", domain.PrinterStatusPaused},
		{"resume", domain.PrinterStatusPrinting},
		{"cancel", domain.PrinterStatusCanceled},
	}
	for _, s := range steps {
		res := f.post(t, "/api/print-control/"+s.path)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: status = %d", s.path, res.StatusCode)
		}
		if f.printer.Status() != s.want {
			t.Fatalf("%s: printer status = %q, want %q", s.path, f.printer.Status(), s.want)
		}
	}
}

func TestUnknownRouteAndMethod(t *testing.T) {
	f := newFixture(t)

	res, err := http.Get(f.server.URL + "/api/print-control/pause")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET pause status = %d, want 405", res.StatusCode)
	}

	res2, err := http.Get(f.server.URL + "/api/nope")
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", res2.StatusCode)
	}
}
