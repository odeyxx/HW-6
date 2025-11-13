# OS Homework – Latency Numbers & Copy-On-Write (Go)

This repo contains my work for the OS homework on:

- Part 1: Latency numbers (Jeff Dean 2009 vs modern values)
- Part 2: Process pages and copy-on-write (COW) on fork

## 1. Latency Numbers

### 1.1 Jeff Dean 2009 numbers

From Jeff Dean’s “Numbers Everyone Should Know” (LADIS 2009):

- L1 cache reference: **0.5 ns**
- Branch mispredict: **5 ns**
- L2 cache reference: **7 ns**
- Mutex lock/unlock: **25 ns**
- Main memory reference: **100 ns**
- Read 1 MB sequentially from memory: **250 µs**
- Round trip within same datacenter: **500 µs**
- Disk seek: **10 ms**
- Read 1 MB sequentially from disk: **20 ms**
- Send packet CA ↔ Netherlands ↔ CA: **150 ms**

### 1.2 Modern comparison (rough 2020s values)

These are approximate ranges based on recent “latency numbers” references and typical hardware:

| Operation                 | 2009           | Modern (2020s)       | Trend / comment                          |
|---------------------------|----------------|----------------------|------------------------------------------|
| L1 cache reference        | 0.5 ns         | 0.5–1 ns             | About the same                           |
| Branch mispredict         | 5 ns           | 3–5 ns               | Slightly better                          |
| L2 cache reference        | 7 ns           | 3–5 ns               | Some improvement                         |
| Mutex lock/unlock         | 25 ns          | 15–30 ns             | Still tens of ns, workload dependent     |
| Main memory reference     | 100 ns         | 60–100 ns            | Slight improvement                       |
| Read 1 MB from memory     | 250 µs         | 20–80 µs             | Much faster (higher DRAM bandwidth)      |
| Same-DC round trip        | 500 µs         | 50–500 µs            | Similar order, low-latency fabrics exist |
| Disk seek (HDD)           | 10 ms          | 4–10 ms              | Better, still “milliseconds”             |
| Read 1 MB from disk (HDD) | 20 ms          | 5–12 ms              | 2–4× faster (more throughput)           |
| CA ↔ NL RTT               | 150 ms         | 120–150 ms           | Similar (speed-of-light bound)          |

**Summary:** Cache and DRAM latency are still in the same ballpark as 2009. Big improvements came from bandwidth (reading 1 MB from memory or disk). Network latency improved a bit but is still limited by propagation delay and network hops.

### benchmarks

The `latency` Go program measures:

- Time to read 1 MB from memory.
- Time to read 1 MB sequentially from disk.
- (Optional) simple TCP round-trip time if you provide a host/port.

Run:

```bash
cd latency
go run ./...
```

You can compare the printed timings to the table above and discuss how close they are.

---

## 2. Processes, Pages, and Copy-On-Write (COW)

### 2.1 What COW is and why it speeds up fork

When a process calls `fork()`, the child should see the same virtual address space as the parent. If the kernel copied every page immediately, `fork()` would be slow for large processes.

With **copy-on-write (COW)**:

- After `fork`, parent and child **share** the same physical pages.
- Page table entries are marked **read-only** and flagged as COW.
- Each physical page keeps a **reference count** of how many processes share it.
- When a process **writes** to a COW page:
  - The CPU raises a **page fault** (because the page is read-only).
  - The kernel allocates a **new physical page**, copies the old data, and updates the faulting process’s PTE to point to the new page (now writable).
  - The shared page’s refcount is decremented and the page is freed when the refcount reaches 0.

This makes `fork()` faster because:

- The kernel doesn’t copy the whole address space up front.
- It only copies pages that are actually written after the fork.
- Many programs call `exec()` soon after `fork()` or barely modify memory, so COW saves time and memory.

### 2.2 Pseudo-code (fork, write fault, and cleanup)

```text
Data structures:

Page:
    phys_addr
    refcount

PTE (page table entry):
    present
    read_only
    cow
    writable
    page -> Page

Process:
    pagetable: map from virtual_page -> PTE
```

```text
function fork_with_cow(parent):
    child = new Process
    child.pagetable = empty

    for each (vpage, pte_parent) in parent.pagetable:
        if not pte_parent.present:
            continue

        // mark parent entry as read-only + COW
        pte_parent.read_only = true
        pte_parent.writable = false
        pte_parent.cow = true

        // child entry points to same physical page
        pte_child = copy(pte_parent)
        pte_child.page = pte_parent.page
        child.pagetable[vpage] = pte_child

        // bump refcount
        pte_parent.page.refcount += 1

    return child
```

```text
function handle_write_fault(proc, addr):
    vpage = align_to_page(addr)
    pte = proc.pagetable[vpage]
    page = pte.page

    if pte.cow and page.refcount > 1:
        // need a private copy
        old_page = page
        old_page.refcount -= 1

        new_page = alloc_page()
        copy_contents(old_page, new_page)

        pte.page = new_page
        pte.cow = false
        pte.read_only = false
        pte.writable = true

        if old_page.refcount == 0:
            free_page(old_page)
    else:
        // already private
        pte.cow = false
        pte.read_only = false
        pte.writable = true
```

```text
function destroy_process(proc):
    for each (vpage, pte) in proc.pagetable:
        if not pte.present:
            continue
        page = pte.page
        page.refcount -= 1
        if page.refcount == 0:
            free_page(page)
```

The Go simulation in `cow/` implements exactly this idea with simple data structures.

---

## 3. How to run the code

### 3.1 Latency program

```bash
cd latency
go run ./...
```

What it does:

- Allocates a 1 MB buffer and reads it in a loop to estimate memory read time.
- Creates or opens a 1 MB file and reads it once to estimate disk read time.
- If `-host` and `-port` are given, it runs a simple TCP RTT test.

### 3.2 COW simulation

```bash
cd cow
go run ./...
```

What it does:

- Creates a parent process with 3 virtual pages.
- Forks a child using copy-on-write.
- Simulates writes in parent and child.
- Shows when a COW copy happens and when pages are freed when processes exit.

---

## 4. DESIGN.md

See `DESIGN.md` for a short description of the program design.

---

## 5. ChatBot Prompt Used

"Latency Numbers (3 pt): Check the Jeff Dean 2009 slide and compare the listed latency numbers with modern values. Include research, sources, and simple benchmarks.

Processes and Pages (3 pt): Explain copy-on-write (COW), why it improves fork latency, and provide pseudo-code for COW including freeing pages.

Coding requirement: Implement Go programs that (1) benchmark latency (e.g., reading 1 MB from memory and disk) and (2) simulate a COW fork with page tables, reference counts, and write-fault handling."
