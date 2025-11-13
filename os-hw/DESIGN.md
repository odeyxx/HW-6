# DESIGN.md

## Overview

This project has two parts:

1. Latency microbenchmarks in Go.
2. A copy-on-write (COW) fork simulation in Go.

The goal is to support the written analysis for the OS homework.

---

## 1. Latency Program Design

File: `latency/latency.go`

### Goals

- Measure simple, reproducible operations:
  - Read 1 MB from memory.
  - Read 1 MB from disk.
  - Optional TCP round-trip.

- Compare these measurements with Jeff Dean’s 2009 latency numbers and approximate modern values.

### Approach

- **Memory read**:
  - Allocate a 1 MB byte slice.
  - Fill it with data so the compiler cannot optimize it away.
  - Loop over the slice, XOR all bytes into a dummy variable.
  - Measure the loop with `time.Now()` and `time.Since()`.

- **Disk read**:
  - Create a 1 MB file if it doesn’t exist.
  - Open the file and read exactly 1 MB into a buffer.
  - Measure the read with `time.Now()` and `time.Since()`.

- **TCP RTT (optional)**:
  - If a host and port are provided, open a TCP connection.
  - Send a short message and read back the reply (e.g., from an echo server).
  - Measure the round-trip time.

The results are printed to stdout so they can be compared to the reference tables.

---

## 2. COW Simulation Design

File: `cow/cow.go`

### Goals

- Model the behavior of copy-on-write for `fork()`:
  - Shared pages after fork.
  - Page copying on write.
  - Reference counting.
  - Freeing pages when processes exit.

- Do this in user-space Go code, not in a real kernel.

### Data Structures

- `Page`:
  - `id`: unique identifier for debugging.
  - `refCount`: how many processes (PTEs) reference this page.
  - `data`: simple string data.

- `PTE` (page table entry):
  - `present`: whether this mapping exists.
  - `readOnly`: indicates read-only mapping.
  - `cow`: whether this is a COW mapping.
  - `writable`: whether the page can be written.
  - `page`: pointer to a `Page`.

- `Process`:
  - `pid`: process ID for logging.
  - `pageTable`: map from virtual page number (int) to `*PTE`.

### Operations

- **forkCOW(parent)**:
  - Create a new `Process` for the child.
  - For each PTE in the parent:
    - Mark the parent’s PTE as `readOnly = true` and `cow = true`.
    - Increment the page’s `refCount`.
    - Create a child PTE pointing to the same page with `readOnly = true`, `cow = true`.
  - This simulates setting up copy-on-write mappings for all pages.

- **write(process, vpage, newData)**:
  - Simulates a write to a virtual page.
  - If the PTE is COW and `refCount > 1`:
    - Decrement the old page’s `refCount`.
    - Allocate a new `Page` with the new data.
    - Update the PTE to point to the new page and clear the `cow`/`readOnly` flags.
    - If the old page’s `refCount` becomes 0, log that it would be freed.
  - If `refCount == 1`, just update the page’s data and clear `cow`/`readOnly`.

- **destroy(process)**:
  - Loop over the page table.
  - Decrement `refCount` for each page.
  - If `refCount` becomes 0, log that the page is freed.

### Execution Flow in `main`

1. Create a parent process with 3 pages:
   - vpage 0: "code"
   - vpage 1: "data"
   - vpage 2: "stack"
2. Call `forkCOW(parent)` to create a child.
3. Call `write` from parent and child on different pages to trigger COW logic.
4. Call `destroy` on child, then parent, to simulate process exit and page freeing.

This demonstrates all the key COW concepts requested in the assignment.
