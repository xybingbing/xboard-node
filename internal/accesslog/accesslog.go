package accesslog

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultQueueSize     = 8192
	defaultFlushInterval = time.Second
)

// Record 是一条用户访问记录，按 JSON Lines 写入每日日志文件。
type Record struct {
	Time        time.Time
	Network     string
	UID         int
	Email       string
	UUID        string
	SourceIP    string
	Destination string
}

// DailyLogger 独立写入用户访问日志，不依赖应用日志系统。
type DailyLogger struct {
	dir           string
	records       chan []byte
	done          chan struct{}
	closed        atomic.Bool
	closeOnce     sync.Once
	workerDone    chan struct{}
	flushInterval time.Duration
}

// NewDailyLogger 创建按天轮转的访问日志写入器。
func NewDailyLogger(dir string) (*DailyLogger, error) {
	return newDailyLogger(dir, defaultFlushInterval)
}

func newDailyLogger(dir string, flushInterval time.Duration) (*DailyLogger, error) {
	if dir == "" {
		return nil, fmt.Errorf("access log dir is empty")
	}
	if flushInterval <= 0 {
		flushInterval = defaultFlushInterval
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create access log dir %q: %w", dir, err)
	}
	l := &DailyLogger{
		dir:           dir,
		records:       make(chan []byte, defaultQueueSize),
		done:          make(chan struct{}),
		workerDone:    make(chan struct{}),
		flushInterval: flushInterval,
	}
	go l.run()
	return l, nil
}

// Log 追加访问记录。队列满时会短暂阻塞调用方，以保证记录不被静默丢弃。
func (l *DailyLogger) Log(record Record) {
	if l == nil || l.closed.Load() {
		return
	}
	if record.Time.IsZero() {
		record.Time = time.Now()
	}
	line := appendRecord(nil, record)
	select {
	case l.records <- line:
	case <-l.done:
	}
}

// Close 刷新缓冲区并停止后台写入协程。
func (l *DailyLogger) Close() error {
	if l == nil {
		return nil
	}
	l.closeOnce.Do(func() {
		l.closed.Store(true)
		close(l.done)
		<-l.workerDone
	})
	return nil
}

func (l *DailyLogger) run() {
	defer close(l.workerDone)

	ticker := time.NewTicker(l.flushInterval)
	defer ticker.Stop()

	var currentDay string
	var currentPath string
	var file *os.File
	var writer *bufio.Writer

	closeCurrent := func() {
		if writer != nil {
			_ = writer.Flush()
			writer = nil
		}
		if file != nil {
			_ = file.Close()
			file = nil
		}
		currentDay = ""
		currentPath = ""
	}
	defer closeCurrent()

	openForDay := func(day string) bool {
		if day != currentDay {
			closeCurrent()
			path := dailyFilePath(l.dir, day)
			nextFile, err := openDailyFile(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "access log open failed: %v\n", err)
				return false
			}
			file = nextFile
			writer = bufio.NewWriterSize(file, 256*1024)
			currentDay = day
			currentPath = path
		}
		return true
	}

	writeLine := func(line []byte) {
		day := dayFromLine(line)
		if day == "" {
			day = time.Now().Format("2006-01-02")
		}
		if !openForDay(day) {
			return
		}
		if _, err := writer.Write(line); err != nil {
			fmt.Fprintf(os.Stderr, "access log write failed: %v\n", err)
		}
	}

	flushAndReopenIfMissing := func() {
		if writer == nil {
			return
		}
		_ = writer.Flush()
		if currentPath == "" {
			return
		}
		if _, err := os.Stat(currentPath); err == nil {
			return
		} else if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "access log stat failed: %v\n", err)
			return
		}

		day := currentDay
		closeCurrent()
		_ = openForDay(day)
	}

	for {
		select {
		case line := <-l.records:
			writeLine(line)
		case <-ticker.C:
			flushAndReopenIfMissing()
		case <-l.done:
			for {
				select {
				case line := <-l.records:
					writeLine(line)
				default:
					flushAndReopenIfMissing()
					return
				}
			}
		}
	}
}

func dailyFilePath(dir, day string) string {
	return filepath.Join(dir, "access-"+day+".log")
}

func openDailyFile(path string) (*os.File, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}

func appendRecord(dst []byte, record Record) []byte {
	when := record.Time.Local().Format("2006-01-02 15:04:05.000")
	dst = append(dst, `{"time":`...)
	dst = strconv.AppendQuote(dst, when)
	dst = append(dst, `,"network":`...)
	dst = strconv.AppendQuote(dst, record.Network)
	dst = append(dst, `,"uuid":`...)
	dst = strconv.AppendQuote(dst, record.UUID)
	dst = append(dst, `,"email":`...)
	dst = strconv.AppendQuote(dst, record.Email)
	dst = append(dst, `,"source_ip":`...)
	dst = strconv.AppendQuote(dst, record.SourceIP)
	dst = append(dst, `,"destination":`...)
	dst = strconv.AppendQuote(dst, record.Destination)
	dst = append(dst, "}\n"...)
	return dst
}

func dayFromLine(line []byte) string {
	const prefix = `{"time":"`
	if len(line) < len(prefix)+10 || string(line[:len(prefix)]) != prefix {
		return ""
	}
	return string(line[len(prefix) : len(prefix)+10])
}
