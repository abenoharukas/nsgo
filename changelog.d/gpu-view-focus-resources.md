### Fixed

- Keep the buffers and textures a `gpu.View` creates in `OnFrame` and `OnResume` alive when its window gains or loses the focus (#3265 by @abenoharukas).
