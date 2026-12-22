# Primary collection

[Protocol and interpretation](../README.md) · [Report](evidence.md) · [Manifest](manifest.json)

In [bundle 001](raw/001.json), A found K = 188. HTTP/2 sent at 470.521 ms before B checked at 470.965 ms. B received the result in time and submitted a 45-token prompt. In the separate UDP trial B checked at 462.843 ms, before A sent at 474.900 ms. B submitted 143 tokens. All three final calls returned 188. Both replay durations fit the HTTP/2 budget of 443.500 µs.

In [bundle 005](raw/005.json) UDP won the live comparison, but the HTTP/2 send followed the poll by 827.083 µs. Neither replay could fit. In [bundle 037](raw/037.json) neither live message was used, yet the UDP replay took 25.417 µs and HTTP/2 took 51.416 µs against a 39.916 µs budget. This was the sole split probe. Replays measure delivery only.
