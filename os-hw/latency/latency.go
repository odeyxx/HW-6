package main

import (
    "flag"
    "fmt"
    "io"
    "math/rand"
    "net"
    "os"
    "time"
)

const oneMB = 1 << 20

func main() {
    host := flag.String("host", "", "host for optional TCP RTT test")
    port := flag.String("port", "0", "port for optional TCP RTT test")
    flag.Parse()

    fmt.Println("== Latency Tests ==")
    testMemoryRead()
    testDiskRead()

    if *host != "" && *port != "0" {
        testTCPRTT(*host, *port)
    }
}

// testMemoryRead measures the time to read 1 MB sequentially from memory.
func testMemoryRead() {
    buf := make([]byte, oneMB)

    // Fill buffer so it is not optimized away.
    for i := range buf {
        buf[i] = byte(i)
    }

    var sum byte
    start := time.Now()
    for _, b := range buf {
        sum ^= b
    }
    elapsed := time.Since(start)

    fmt.Printf("Memory: 1 MB read in %v (dummy sum=%d)
", elapsed, sum)
}

// testDiskRead measures the time to read 1 MB sequentially from a file.
func testDiskRead() {
    filename := "test_1mb.bin"

    // Create file if it does not exist.
    if _, err := os.Stat(filename); err != nil {
        data := make([]byte, oneMB)
        if _, err := rand.Read(data); err != nil {
            fmt.Println("Error filling data for test file:", err)
            return
        }
        if err := os.WriteFile(filename, data, 0644); err != nil {
            fmt.Println("Error writing test file:", err)
            return
        }
    }

    f, err := os.Open(filename)
    if err != nil {
        fmt.Println("Error opening test file:", err)
        return
    }
    defer f.Close()

    buf := make([]byte, oneMB)
    start := time.Now()
    n, err := io.ReadFull(f, buf)
    elapsed := time.Since(start)

    if err != nil && err != io.EOF {
        fmt.Println("Error reading test file:", err)
        return
    }

    fmt.Printf("Disk: read %d bytes (target 1 MB) in %v
", n, elapsed)
}

// testTCPRTT measures a simple TCP round-trip time if an echo server is available.
func testTCPRTT(host, port string) {
    addr := net.JoinHostPort(host, port)
    conn, err := net.Dial("tcp", addr)
    if err != nil {
        fmt.Println("Error dialing TCP:", err)
        return
    }
    defer conn.Close()

    msg := []byte("ping")
    buf := make([]byte, len(msg))

    start := time.Now()
    if _, err := conn.Write(msg); err != nil {
        fmt.Println("Error writing to TCP:", err)
        return
    }
    if _, err := io.ReadFull(conn, buf); err != nil {
        fmt.Println("Error reading from TCP:", err)
        return
    }
    elapsed := time.Since(start)

    fmt.Printf("TCP RTT to %s: %v
", addr, elapsed)
}
