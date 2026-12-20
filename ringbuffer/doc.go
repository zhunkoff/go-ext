// Package ringbuffer provides generic, fixed-capacity FIFO circular buffers.
// Both Buffer and SyncBuffer support rejecting insertions or overwriting the
// oldest element when full. Buffer is suitable for single-goroutine use or
// external synchronization. SyncBuffer supports multiple concurrent producers
// and consumers, with atomic individual operations.
package ringbuffer
