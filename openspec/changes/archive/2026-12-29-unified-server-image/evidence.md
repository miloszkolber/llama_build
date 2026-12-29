# Verification

The deployment owner recorded both outgoing references and confirmed clean exit of both runtimes after five minutes idle. All three proxy health checks then passed without waking them. The Gate removal and server requirement deltas were merged before archive.

Go tests and vet, 31 Python tests, eight documentation tests, strict OpenSpec validation, example Compose rendering and actionlint passed before publication.

Both server attempts in Actions run 52393728067 failed parsing the unused Intel oneAPI APT index. The successful Gate job did not publish a server. Revision `62ac2d3` restricts OS package resolution to Ubuntu and collects both binaries and their dependencies once. Driver assets and oneDNN remain checksum-verified.

Run 52404287909 published both tags at `sha256:6cdceedca827f92480d584c003623ad4487cf90399ead16602bc0ac0d4813824` (llama.cpp v1.2.0 and whisper.cpp v1.9.6). Do not deploy this digest. Isolated GPU generation returned 42 with resident VRAM and compute activity. English and Polish WAV passed, but the upstream JFK MP3 produced no speech even as the first request. The prior Vulkan image decoded the same MP3 and the candidate recognized its externally decoded WAV. Skipping miniaudio by environment did not affect the multipart memory overload.

Revision `1d5606a` compiles the decoder object with GCC and checks the length and energy of both decoded samples before linking. The standalone object check passed in the development container against the release source, as did 31 Python tests. This is not a substitute for final-image transcription.

Run 52413518514 published both tags at `sha256:42ab8ba43d704c968e8dc2ef3a6790e6c9c2312bc27bb653eb894960ba800b8c`. The pulled digest and both stable release labels matched. Isolated checks passed English WAV and MP3, Polish WAV, automatic and explicit Spanish silence, restart and GPU generation. Both deployed runtimes matched this digest. Speech, silence and arithmetic passed through Gate. Gate sources and tests were copied byte-for-byte to service_build at `9028b12`. Its GitHub profile tests passed. Package access is tracked by that repository.
