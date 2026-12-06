# NOTICE / Third-party notices

This project ships binaries and content derived from third-party works. Each
entry lists the component, its license, and what we carry forward.

## Kensaku (bundled engine sidecar)

- Upstream: https://github.com/yjid/kensaku
- Pinned: tag `v1.0.20`, commit `9619248b8edb8a083c074f57657736693258c724`
- License: MIT, Copyright (c) 2026 Yash Jangid

```
MIT License

Copyright (c) 2026 Yash Jangid

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

- What we redistribute: the upstream `kensaku-daemon` binary, built from the
  pinned tag, run as a managed sidecar process. We do not currently vendor or
  modify Kensaku source (ADR 0001 §2.3; if that changes, per-file
  derived-from headers and a `third_party/kensaku/` provenance record are
  mandatory).
- Notes: ONNX Runtime 1.31 (MIT, loaded dynamically via `ORT_DYLIB_PATH`) and
  the PP-OCRv6 tiny models (Apache-2.0) are pulled in by the engine and carry
  their own notices. The optional Indra OCR pack is under a modified
  OpenRAIL license that restricts commercial use — it is NOT bundled and MUST
  NOT be bundled (ADR 0001 E37).
