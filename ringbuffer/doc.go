// Package ringbuffer provides generic, fixed-capacity FIFO circular buffers.
// Buffer supports rejecting insertions or overwriting the oldest element when
// full, and is suitable for single-goroutine use or external synchronization.
package ringbuffer
