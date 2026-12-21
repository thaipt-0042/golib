package importer

import (
	"context"
	"errors"
	"time"
)

// ImportSources nhập đồng thời từ nhiều nguồn giả lập bằng Group; nguồn `failing`
// cố ý trả lỗi checksum. Lỗi đầu tiên huỷ các nguồn còn lại.
func ImportSources(ctx context.Context, st *SafeStore, sources map[string]time.Duration, failing string) error {
	g, ctx := WithContext(ctx)
	for name, d := range sources {
		g.Go(func() error {
			lines, err := FetchSource(ctx, name, d)
			if err != nil {
				return err
			}
			if name == failing {
				return errors.New(name + ": checksum mismatch")
			}
			for _, ln := range lines {
				if b, err := parseLine(ln); err == nil {
					st.Add(b)
				}
			}
			return nil
		})
	}
	return g.Wait()
}
