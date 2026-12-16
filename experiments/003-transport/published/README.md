# Original transport measurements

[Design and interpretation](../README.md) · [Evidence](evidence.md) · [Manifest](manifest.json) · [Source ID](revision)

Each raw JSON line is one search. The three files contain 360 searches apiece. LatencyNS lists receiver samples in nanoseconds. Sort each list and take the element at one-based rank ceil(n / 2). Compare the HTTP/2 and UDP medians for matching seed, repetition and interval 3. The 60 paired differences sum to 2,795,911 ns, giving 46.60 µs per pair. The bootstrap resamples the 20 seed means.

A different question is how long a typical message took across searches. Pooling all interval-3 messages gives p50 values of 104.67 µs for HTTP/2, 49.58 µs for TCP and 63.00 µs for UDP. Searches that send more updates contribute more observations to this summary.
