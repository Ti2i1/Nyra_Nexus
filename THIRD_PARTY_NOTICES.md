# Third-party notices

Nyra_Nexus contains its Python source, fixtures, research records and original SVG diagrams. The Python package declares zero third-party runtime Python dependencies. The release archive carries no external model weights, executables, SDKs, system packages or proprietary provider credentials. Dependencies below are installed, invoked or accessed separately.

| Component | Role | Terms or upstream license |
| --- | --- | --- |
| Python and its standard library | Runtime, including the SQLite interface | [Python Software Foundation and accompanying licenses](https://docs.python.org/3/license.html) |
| SQLite | Persistence through Python's sqlite3 module | [SQLite public-domain dedication](https://sqlite.org/copyright.html) |
| Git | Worktrees, commits and atomic ref updates | [Git upstream COPYING](https://github.com/git/git/blob/master/COPYING) |
| Bubblewrap | Test process isolation | [LGPL 2.1 text and upstream notices](https://github.com/containers/bubblewrap/blob/main/COPYING) |
| libseccomp | Generation of the sandbox filter through ctypes | [LGPL 2.1 text and upstream notices](https://github.com/seccomp/libseccomp/blob/main/LICENSE) |
| util-linux prlimit | Process resource limits | [Component licensing inventory](https://github.com/util-linux/util-linux/blob/master/README.licensing) |
| setuptools and wheel | Build and verification tools | [setuptools](https://github.com/pypa/setuptools/blob/main/LICENSE) · [wheel](https://github.com/pypa/wheel/blob/main/LICENSE.txt) |
| GitHub Actions checkout and setup-python | CI actions referenced by commit | [checkout MIT license](https://github.com/actions/checkout/blob/d23441a48e516b6c34aea4fa41551a30e30af803/LICENSE) · [setup-python MIT license](https://github.com/actions/setup-python/blob/ece7cb06caefa5fff74198d8649806c4678c61a1/LICENSE) |
| llama.cpp | Optional local inference and hardware benchmark | [MIT license for the studied release](https://github.com/ggml-org/llama.cpp/blob/b12870/LICENSE) |
| Ollama and Atomic Chat | Optional local API servers | [Ollama upstream license](https://github.com/ollama/ollama/blob/main/LICENSE) · [Atomic Chat upstream repository](https://github.com/AtomicBot-ai/Atomic-Chat) |
| NVIDIA driver and CUDA | Optional GPU runtime | [CUDA toolkit license](https://docs.nvidia.com/cuda/eula/index.html) and applicable driver terms |
| Codex CLI, Claude Messages and Gemini GenerateContent | Optional CLI or hosted service integrations | [Codex source license](https://github.com/openai/codex/blob/main/LICENSE) · [OpenAI terms](https://openai.com/policies/) · [Anthropic legal terms](https://www.anthropic.com/legal) · [Gemini API terms](https://ai.google.dev/gemini-api/terms) |

## Model artifacts

Research records identify the checkpoint, quantization and revision where available. Review the license of the specific model, the quantization distributor's notices and any applicable use policy before obtaining, distributing or deploying weights. A GGUF container format confers no permission. The [historical model study](docs/local-models.md) flags the Qwen2.5-Coder-3B research-license restriction. [Qwen2.5-Coder-3B license](https://huggingface.co/Qwen/Qwen2.5-Coder-3B-Instruct/blob/main/LICENSE) · [Qwen3.5-4B model card](https://huggingface.co/Qwen/Qwen3.5-4B) · [Qwen3.5-9B model card](https://huggingface.co/Qwen/Qwen3.5-9B)

This inventory describes the source release. If a later package ships dependencies or model weights, review the actual versions and distribution obligations, including notices, license texts and any applicable source obligations. Product and service names identify integrations and confer no trademark or endorsement rights.


## Portable console artifacts

The separately built portable packages include CPython and PyInstaller runtime components. Python and PyInstaller license texts accompany each build. PyInstaller documents its bootloader exception for distributed applications. Debian and Ubuntu builds copy available upstream-package notices for bundled shared libraries. The Linux sandbox loads the independently installed libseccomp. Review the dependency notices and any platform redistributables before redistribution. [PyInstaller license and exception](https://pyinstaller.org/en/stable/license.html)
