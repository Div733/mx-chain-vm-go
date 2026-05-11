package wasmer2

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/multiversx/mx-chain-vm-go/executor"
)

var _ = (executor.Memory)((*Wasmer2Memory)(nil))

// Wasmer2Instance represents a WebAssembly instance.
type Wasmer2Memory struct {
	// The underlying WebAssembly instance.
	cgoInstance *cWasmerInstanceT
}

// Length calculates the memory length (in bytes).
func (memory *Wasmer2Memory) Length() uint32 {
	return uint32(cWasmerMemoryDataLength(memory.cgoInstance))
}

// Data returns a slice of bytes over the WebAssembly memory.
// The returned slice is only valid until the next Grow() call.
// Callers must not retain the slice across any operation that may grow memory.
// Use ReadMemory for a safe copy.
//
//nolint:govet
func (memory *Wasmer2Memory) Data() []byte {
	length := memory.Length()
	data := (*uint8)(cWasmerMemoryData(memory.cgoInstance))
	if data == nil || length == 0 {
		return []byte{}
	}
	return unsafe.Slice(data, length)
}

// ReadMemory returns a stable copy of the requested memory range.
// Safe to retain across Grow() calls.
func (memory *Wasmer2Memory) ReadMemory(offset uint32, length uint32) ([]byte, error) {
	totalLen := memory.Length()
	end := uint64(offset) + uint64(length)
	if end > uint64(totalLen) {
		return nil, errors.New("memory range out of bounds")
	}

	rawPtr := (*uint8)(cWasmerMemoryData(memory.cgoInstance))
	if rawPtr == nil {
		return nil, errors.New("memory data pointer is nil")
	}

	copied := make([]byte, length)
	copy(copied, unsafe.Slice(rawPtr, totalLen)[offset:end])
	return copied, nil
}

// Grow the memory by a number of pages (65kb each).
func (memory *Wasmer2Memory) Grow(numberOfPages uint32) error {
	var growResult = cWasmerMemoryGrow(memory.cgoInstance, cUint32T(numberOfPages))

	if growResult != cWasmerOk {
		var lastError, err = GetLastError()
		var errorMessage = "Failed to grow the memory:\n    %s"

		if err != nil {
			errorMessage = fmt.Sprintf(errorMessage, "(unknown details)")
		} else {
			errorMessage = fmt.Sprintf(errorMessage, lastError)
		}

		return fmt.Errorf("memory grow error: %s", errorMessage)
	}

	return nil
}

// Destroy destroys inner memory. Does nothing in wasmer2.
func (memory *Wasmer2Memory) Destroy() {
}

// IsInterfaceNil returns true if underlying object is nil
func (memory *Wasmer2Memory) IsInterfaceNil() bool {
	return memory == nil
}
