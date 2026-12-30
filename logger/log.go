package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

var (
	mu      sync.RWMutex
	wmu     sync.Mutex
	wait    sync.WaitGroup
	logCh   chan []byte
	Writer  io.Writer = os.Stdout
	useFile bool
	closed  = true
)

func Open(logMax int) {
	mu.Lock()
	defer mu.Unlock()
	if !closed {
		return
	}
	if logMax < 1 {
		logMax = 2048
	}

	logCh = make(chan []byte, logMax)
	closed = false
	wait.Add(1)
	go loop(logCh)
}

func loop(ch chan []byte) {
	defer wait.Done()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case now := <-ticker.C:
			checkFile(now)
		case logBytes, ok := <-ch:
			if !ok {
				return
			}
			writeLog(logBytes)
		}
	}
}

func checkFile(now time.Time) {
	wmu.Lock()
	defer wmu.Unlock()
	if !useFile {
		return
	}
	w, ok := Writer.(*File)
	if !ok {
		return
	}
	if err := w.Check(now); err != nil {
		fmt.Printf("check file error: %s\n", err)
	}
}

func writeLog(logBytes []byte) {
	wmu.Lock()
	defer wmu.Unlock()
	if _, err := Writer.Write(logBytes); err != nil {
		fmt.Printf("record log error: %s\n", err)
	}
}

func UseFile(path string) {
	file := NewFile(path)
	if file == nil {
		return
	}

	if err := file.Open(); err != nil {
		return
	}

	wmu.Lock()
	if old, ok := Writer.(*File); ok && old != nil && old != file {
		old.Close()
	}
	Writer = file
	useFile = true
	wmu.Unlock()
}

func Append(logBytes []byte) {
	if logBytes == nil {
		return
	}

	mu.RLock()
	ch := logCh
	isClosed := closed
	if !isClosed && ch != nil {
		select {
		case ch <- logBytes:
		default:
		}
	}
	mu.RUnlock()
}

func Close() {
	mu.Lock()
	if closed || logCh == nil {
		mu.Unlock()
		return
	}
	close(logCh)
	closed = true
	mu.Unlock()

	wait.Wait()

	wmu.Lock()
	if useFile {
		if w, ok := Writer.(*File); ok {
			w.Close()
		}
		useFile = false
		Writer = os.Stdout
	}
	wmu.Unlock()
}
