package miner

import (
	"testing"
)

func BenchmarkChunkSearcher(b *testing.B) {
	prefix := make([]byte, 64)
	suffix := []byte("wallet-address-suffix")
	search := newChunkSearcher(prefix, suffix, 60)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		search.mine(int64(i*chunkSize), 1, chunkSize)
	}
	b.StopTimer()

	totalHashes := float64(b.N) * float64(chunkSize)
	mhPerSec := (totalHashes / b.Elapsed().Seconds()) / 1e6
	b.ReportMetric(mhPerSec, "MH/s")
	b.Logf("core=%s", coreName)
}

func BenchmarkChunkSearcherParallel(b *testing.B) {
	prefix := make([]byte, 64)
	suffix := []byte("wallet-address-suffix")

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		search := newChunkSearcher(prefix, suffix, 60)
		var nonce int64
		for pb.Next() {
			search.mine(nonce, 1, chunkSize)
			nonce += chunkSize
		}
	})
	b.StopTimer()

	totalHashes := float64(b.N) * float64(chunkSize)
	mhPerSec := (totalHashes / b.Elapsed().Seconds()) / 1e6
	b.ReportMetric(mhPerSec, "MH/s")
}
