package main

import (
	"bufio"
	"io"
	"os"
	"sync"
	"time"
)

// There are different ways to persist data depending on your needs:

// RDB (Redis Database): This is a snapshot of the data that is created at regular intervals according to the configuration.
// For example, every 3 minutes or every 10 minutes, depending on how you configure it.
// In this method, Redis takes a complete copy of the data in memory and saves it to a file.
// When a restart or crash occurs, the data is reloaded from the RDB file.

// AOF (Append only file): In this method, Redis records each command in the file as RESP.
// When a restart occurs, Redis reads all the RESP commands from the AOF file and executes them in memory.

// hold the file that will be stored on disk and a bufio.Reader to read the RESP commands from the file.
type Aof struct {
	file *os.File
	rd   *bufio.Reader
	mu   sync.Mutex
}

// we first create the file if it doesn’t exist or open it if it does.
// Then, we create the bufio.Reader to read from the file.
// We start a goroutine to sync the AOF file to disk every 1 second while the server is running.
func NewAof(path string) (*Aof, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return nil, err
	}

	aof := &Aof{
		file: f,
		rd:   bufio.NewReader(f),
	}

	// Start a goroutine to sync AOF to disk every 1 second
	go func() {
		for {
			aof.mu.Lock()

			aof.file.Sync()

			aof.mu.Unlock()

			time.Sleep(time.Second)
		}
	}()

	return aof, nil
}

// ensures that the file is properly closed when the server shuts down.
func (aof *Aof) Close() error {
	aof.mu.Lock()
	defer aof.mu.Unlock()

	return aof.file.Close()
}

// used to write the command to the AOF file whenever we receive a request from the client.
func (aof *Aof) Write(value Value) error {
	aof.mu.Lock()
	defer aof.mu.Unlock()

	_, err := aof.file.Write(value.Marshal())
	if err != nil {
		return err
	}

	return nil
}

func (aof *Aof) Read(callback func(value Value)) error {
	aof.mu.Lock()
	defer aof.mu.Unlock()

	resp := NewResp(aof.file)

	for {
		value, err := resp.Read()
		if err == nil {
			callback(value)
		}
		if err == io.EOF {
			break
		}
		return err
	}

	return nil
}
