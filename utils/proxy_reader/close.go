package proxy_reader

func (b *ProxyReader) Close() {
	if b != nil && b.callable != nil {
		b.finish <- true
		b.processed.Store(b.totalBytes)
		b.callable(b.totalBytes, b.totalBytes)
	}
}
