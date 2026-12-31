package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"sync/atomic"
	"time"
)

func main() {
	target := flag.String("target", "", "hedef IP:port (zorunlu)")
	dur := flag.Duration("dur", 30*time.Second, "süre")
	workers := flag.Int("workers", 8, "paralel gönderici")
	size := flag.Int("size", 64, "paket boyutu byte")
	flag.Parse()

	if *target == "" {
		fmt.Println("hata: -target gerekli, örn: -target 1.2.3.4:80")
		os.Exit(1)
	}
	addr, err := net.ResolveUDPAddr("udp", *target)
	if err != nil {
		fmt.Println("resolve hatası:", err)
		os.Exit(1)
	}

	payload := make([]byte, *size)
	var sent, errs atomic.Uint64
	deadline := time.Now().Add(*dur)

	for w := 0; w < *workers; w++ {
		go func() {
			conn, err := net.DialUDP("udp", nil, addr)
			if err != nil {
				errs.Add(1)
				return
			}
			defer conn.Close()
			for time.Now().Before(deadline) {
				if _, err := conn.Write(payload); err != nil {
					errs.Add(1)
				} else {
					sent.Add(1)
				}
			}
		}()
	}

	start := time.Now()
	for time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	elapsed := time.Since(start).Seconds()

	s := sent.Load()
	pps := float64(s) / elapsed
	mbps := pps * float64(*size+42) * 8 / 1_000_000 // +42 UDP/IP header

	fmt.Printf("─ node özeti ─\n")
	fmt.Printf("hedef      : %s\n", *target)
	fmt.Printf("süre       : %.1f sn\n", elapsed)
	fmt.Printf("gönderilen : %d paket\n", s)
	fmt.Printf("hata       : %d\n", errs.Load())
	fmt.Printf("PPS        : %.0f\n", pps)
	fmt.Printf("≈ Mbps     : %.1f\n", mbps)
}
