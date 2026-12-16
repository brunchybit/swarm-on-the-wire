# Swarm on the Wire

**How much work does a swarm waste while it waits for news from its peers?**

Swarm on the Wire is a local Go experiment that measures how message delivery affects a cooperative search. Workers look for the smallest integer in a dataset. If one worker finds 42, another can skip a block whose values are all at least 75. Until the news arrives, that worker may scan the whole block.

The pilot uses synthetic workers and real loopback sockets. You can run it without a model, API key, or external service.

## Run the pilot

From the repository root, use Go 1.22 or newer. The runner uses only the standard library and opens temporary ports on localhost.

```sh
go run . -workers 4 -seed 42 -pairs 2 -delay 1ms -loss 0.25
```

You’ll get 12 lines of JSON. Each of two seeds produces two searches, one with a zero that allows an early stop and one without. Each search runs under three policies in shuffled order.

| Mode | How the coordinator shares a new minimum |
| --- | --- |
| `fifo` | Queues improvements in order over a persistent HTTP/2 stream |
| `latest` | Replaces unsent improvements with the newest one over HTTP/2 |
| `udp` | Uses the same replacement rule and sends UDP datagrams |

The coordinator can broadcast once every three rounds. This gives updates time to pile up. The loss flag discards a fraction of UDP attempts before transmission. Workers report results through reliable in-process channels in every mode.

## Read the results

Compare rows with the same `Seed` and `Zero` values.

1. Check that `Answer` equals `Expected`, the minimum found by scanning every value. The runner stops on a mismatch.
2. Compare `Wasted` for `fifo` and `latest`. It counts values scanned even though the coordinator already knew enough to skip them. This comparison keeps HTTP/2 fixed while changing the queue.
3. Compare `latest` and `udp`. Try running again with `-loss 0` to see how simulated loss affects the UDP result. Use `go run . -h` for all options.

`ElapsedNS` measures one search. Workers share a process and synchronize each round. HTTP/2 uses TLS and UDP is unencrypted. These differences limit what timing results can tell us about transport speed or AI agent performance.

See the [research plan](docs/research-plan.md) for the hypothesis, metric definitions, and planned multi-host, language model, and browser experiments.
