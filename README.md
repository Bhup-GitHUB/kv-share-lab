# kv-share-lab

`kv-share-lab` models how sharing key-value caches across transformer layers affects memory and prefill work. It compares full caching, shared caching, and shared caching with 8-bit values.

```text
kv_bytes_per_token = 2 * layers * own_kv_fraction * kv_heads * head_dim * kv_bits / 8
kv_bytes = kv_bytes_per_token * context_tokens
max_context = floor(budget_bytes / kv_bytes_per_token)
prefill_layer_passes = prompt_tokens * layers * own_kv_fraction
decode_layer_passes = output_tokens * layers
prefill_ms = prefill_layer_passes * ms_per_pass
decode_ms = decode_layer_passes * ms_per_pass
ttft_ms = (prefill_layer_passes + layers) * ms_per_pass
```

```console
$ go run . compare
1 GB KV budget, 2000 prompt tokens, 0.01 ms per layer pass

Preset       KV per 1k (MiB)  Max context (tokens)  Prefill work  TTFT (ms)
normal       125.0000         7629                  100.00%       640.32
shared       78.1250          12207                 62.50%        400.32
shared-8bit  39.0625          24414                 62.50%        400.32

Apple reports the sharing fractions and omits layer counts. The model shape is illustrative.
```

Layer counts are illustrative, the sharing fractions are Apple's, and the results estimate memory and layer passes with an assumed cost per pass in place of device measurements.

Section 2.1 describes the 62.5% / 37.5% split and section 6 describes the 8-bit KV cache. [Apple Intelligence Foundation Language Models: Tech Report 2025 (arXiv 2507.13575)](https://arxiv.org/html/2507.13575v3)
