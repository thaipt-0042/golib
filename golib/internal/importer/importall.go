package importer

import (
	"sync"
	"sync/atomic"
)

// ImportAll chạy worker pool: `workers` goroutine cùng đọc từ channel jobs,
// parse từng dòng và ghi vào SafeStore. Bộ đếm dùng atomic để không có data race.
func ImportAll(lines []string, workers int, st *SafeStore) (added, bad int) {
	jobs := make(chan string)
	var nAdded, nBad atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for ln := range jobs { // dừng khi jobs bị close
				b, err := parseLine(ln)
				if err != nil {
					nBad.Add(1)
					continue
				}
				if st.Add(b) {
					nAdded.Add(1)
				}
			}
		})
	}
	for _, ln := range lines {
		jobs <- ln
	}
	close(jobs) // báo cho worker: hết việc
	wg.Wait()
	return int(nAdded.Load()), int(nBad.Load())
}
