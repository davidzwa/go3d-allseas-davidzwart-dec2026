package domain

import "errors"

var ErrPrinterBusy = errors.New("printer is busy")
var ErrPrinterNotPrinting = errors.New("printer is not printing")
var ErrPrinterNotPaused = errors.New("printer is not paused")
