package errors

import (
	"fmt"
	"io"
	"runtime"
	"strconv"
)

// stackTracer is an interface for errors that have stack traces
type stackTracer interface {
	StackTrace() StackTrace
}

// StackTrace is a slice of program counters
type StackTrace []uintptr

// Frame represents a single frame in a stack trace
type Frame uintptr

// pc returns the program counter for this frame
func (f Frame) pc() uintptr { return uintptr(f) }

// file returns the file name for this frame
func (f Frame) file() string {
	fn := runtime.FuncForPC(f.pc())
	if fn == nil {
		return "unknown"
	}
	file, _ := fn.FileLine(f.pc())
	return file
}

// line returns the line number for this frame
func (f Frame) line() int {
	fn := runtime.FuncForPC(f.pc())
	if fn == nil {
		return 0
	}
	_, line := fn.FileLine(f.pc())
	return line
}

// name returns the function name for this frame
func (f Frame) name() string {
	fn := runtime.FuncForPC(f.pc())
	if fn == nil {
		return "unknown"
	}
	return fn.Name()
}

// Format formats the frame according to the fmt.Formatter interface
func (f Frame) Format(s fmt.State, verb rune) {
	switch verb {
	case 's':
		switch {
		case s.Flag('+'):
			io.WriteString(s, f.name())
			io.WriteString(s, "\n\t")
			io.WriteString(s, f.file())
		default:
			io.WriteString(s, f.file())
		}
	case 'd':
		io.WriteString(s, strconv.Itoa(f.line()))
	case 'n':
		io.WriteString(s, f.name())
	case 'v':
		f.Format(s, 's')
		io.WriteString(s, ":")
		f.Format(s, 'd')
	}
}

// StackTrace returns the stack trace for this error
func (st StackTrace) StackTrace() StackTrace {
	return st
}

// Format formats the stack trace
func (st StackTrace) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		switch {
		case s.Flag('+'):
			for _, pc := range st {
				f := Frame(pc)
				fmt.Fprintf(s, "\n%+s:%d", f, f.line())
			}
		}
	}
}

// captureStack captures the current stack trace, skipping 'skip' frames
func captureStack(skip int) StackTrace {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(skip+2, pcs[:])
	return pcs[0:n]
}
