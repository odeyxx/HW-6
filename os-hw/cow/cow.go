package main

import "fmt"

// Page simulates a physical page frame.
type Page struct {
    id       int
    refCount int
    data     string
}

// PTE simulates a page table entry.
type PTE struct {
    present  bool
    readOnly bool
    cow      bool
    writable bool
    page     *Page
}

// Process holds a simple page table.
type Process struct {
    pid       int
    pageTable map[int]*PTE // vpage -> PTE
}

var nextPID = 1
var nextPageID = 1

// newPage allocates a new page with refCount = 1.
func newPage(data string) *Page {
    p := &Page{
        id:       nextPageID,
        refCount: 1,
        data:     data,
    }
    nextPageID++
    return p
}

// newProcess allocates a new process with an empty page table.
func newProcess() *Process {
    p := &Process{
        pid:       nextPID,
        pageTable: make(map[int]*PTE),
    }
    nextPID++
    return p
}

// forkCOW forks a process using copy-on-write.
func forkCOW(parent *Process) *Process {
    child := newProcess()
    fmt.Printf("Fork: parent=%d -> child=%d\n", parent.pid, child.pid)

    for vpage, parentPTE := range parent.pageTable {
        if !parentPTE.present {
            continue
        }

        // Mark parent entry as read-only + COW.
        parentPTE.readOnly = true
        parentPTE.writable = false
        parentPTE.cow = true

        // Child PTE points to same page.
        childPTE := &PTE{
            present:  true,
            readOnly: true,
            cow:      true,
            writable: false,
            page:     parentPTE.page,
        }
        child.pageTable[vpage] = childPTE

        // Increase refCount on the shared page.
        parentPTE.page.refCount++
        fmt.Printf("  vpage=%d now shared: page=%d refCount=%d\n",
            vpage, parentPTE.page.id, parentPTE.page.refCount)
    }

    return child
}

// writePage simulates a write to a virtual page and performs COW if needed.
func writePage(proc *Process, vpage int, newData string) {
    pte, ok := proc.pageTable[vpage]
    if !ok || !pte.present {
        fmt.Printf("Proc %d write to vpage=%d: page not present\n", proc.pid, vpage)
        return
    }

    fmt.Printf("Proc %d write to vpage=%d (page=%d refCount=%d cow=%v)\n",
        proc.pid, vpage, pte.page.id, pte.page.refCount, pte.cow)

    if pte.cow && pte.page.refCount > 1 {
        // Need a private copy.
        oldPage := pte.page
        oldPage.refCount--

        newPage := newPage(newData)
        pte.page = newPage
        pte.cow = false
        pte.readOnly = false
        pte.writable = true

        fmt.Printf("  COW: created new page=%d for proc %d (oldPage=%d refCount=%d)\n",
            newPage.id, proc.pid, oldPage.id, oldPage.refCount)

        if oldPage.refCount == 0 {
            fmt.Printf("  Freeing old page=%d\n", oldPage.id)
        }
    } else {
        // Already private; just update data and flags.
        pte.cow = false
        pte.readOnly = false
        pte.writable = true
        pte.page.data = newData
        fmt.Printf("  No COW needed. Write in-place on page=%d\n", pte.page.id)
    }
}

// destroyProcess simulates process exit and frees pages when refCount hits 0.
func destroyProcess(proc *Process) {
    fmt.Printf("Destroy process pid=%d\n", proc.pid)
    for vpage, pte := range proc.pageTable {
        if !pte.present {
            continue
        }
        page := pte.page
        page.refCount--
        fmt.Printf("  vpage=%d page=%d refCount=%d\n", vpage, page.id, page.refCount)
        if page.refCount == 0 {
            fmt.Printf("  Freeing page=%d\n", page.id)
        }
    }
}

func main() {
    // Create parent process with 3 pages.
    parent := newProcess()
    parent.pageTable[0] = &PTE{present: true, writable: true, page: newPage("code")}
    parent.pageTable[1] = &PTE{present: true, writable: true, page: newPage("data")}
    parent.pageTable[2] = &PTE{present: true, writable: true, page: newPage("stack")}

    fmt.Printf("Initial parent pid=%d\n", parent.pid)

    // Fork with COW.
    child := forkCOW(parent)

    // Writes that may trigger COW.
    writePage(parent, 1, "parent-data-updated")
    writePage(child, 2, "child-stack-updated")
    writePage(child, 2, "child-stack-updated-again")

    // Destroy processes and free pages when no longer used.
    destroyProcess(child)
    destroyProcess(parent)
}
