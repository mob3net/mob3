package app

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/fileaccess"
)

// preparePDFFile reads one explicit local PDF through the app-owned file
// boundary. The engine receives only bytes and display metadata.
func preparePDFFile(o *runOptions) error {
	if o == nil || o.PDFFile == "" {
		return nil
	}
	access := fileaccess.New(fileaccess.Config{Enabled: !o.NoFileTransfer})
	data, err := access.Read(o.PDFFile, engine.PDFInputLimit())
	if err != nil {
		switch {
		case errors.Is(err, fileaccess.ErrDisabled):
			return fmt.Errorf("-pdf-file: file transfer is disabled")
		case errors.Is(err, fileaccess.ErrTooLarge):
			return fmt.Errorf("-pdf-file: file exceeds the %d MiB PDF limit", engine.PDFInputLimit()>>20)
		default:
			return fmt.Errorf("-pdf-file: %w", err)
		}
	}
	if !engine.LooksLikePDF("", data) {
		return errors.New("-pdf-file: file is not a PDF")
	}
	o.PDFData = data
	o.PDFName = filepath.Base(o.PDFFile)
	o.Target = "about:blank"
	o.TargetSet = true
	return nil
}
