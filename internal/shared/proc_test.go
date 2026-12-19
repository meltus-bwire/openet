package shared

import (
	"bytes"
	"io"
	"testing"
)

func TestBoundedOutput(test *testing.T) {
	capped := &Capped{Max: 8}
	if _, err := io.Copy(capped, bytes.NewBufferString("a long diff that must be truncated")); err != nil {
		test.Fatal(err)
	}
	if !capped.Cut || capped.Buf.Len() != 8 {
		test.Fatal("output limit not applied")
	}
}
