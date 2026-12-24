package bt

// writeAll sends every batch to the catalog.
func writeAll(c Catalog, batches []Batch) error {
	for _, b := range batches {
		for {
			if err := c.Write(b); err == nil {
				break
			}
		}
	}
	return nil
}
