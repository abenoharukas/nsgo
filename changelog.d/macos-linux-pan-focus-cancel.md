### Fixed

- Preserve GPU resources created in `gpu.View` `OnFrame` and `OnResume` callbacks across window focus and lifecycle changes by keeping the frame loop owned by the view's scope rather than the lifecycle effect's transient owner.
- Cancel in-progress pan gestures on macOS and Linux when a window loses focus, preventing stale translation deltas when focus returns.
