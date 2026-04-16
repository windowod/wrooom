# Agent Context

This project is a small 2D racing game written in Go with Ebiten.

## Project Map

- `main.go` starts the game.
- `game/` contains the game loop, rendering, camera, and decorative scenery.
- `track/` builds the closed track geometry and handles line-crossing checks.
- `physics/` simulates the car state, drivetrain, steering, braking, and drag.
- `race/` tracks lap timing and best lap.
- `consts/` stores shared tuning values, dimensions, and authored track points.
- `geom/` provides small 2D vector helpers.

## Gameplay

- The car is controlled with `WASD`.
- `W` is throttle.
- `Space` is the primary brake.
- `S` is a weaker fallback brake.
- `A` and `D` steer.
- `Esc` exits the game.
- If the car leaves the track, it is reset to the start position.
- Lap time, best lap, gear, and speed are shown in the HUD.

## Rendering

- The track is rendered as a filled polygon with curbs on turning sections.
- The car is now drawn as a top-down sprite from `game/assets/car.png`.
- The car sprite is rotated with `consts.CarRenderHeadingOffset` so it matches physics heading.
- HUD text is drawn manually and scaled up in the top-right corner.
- Decorative trees and grandstands are placed procedurally from the track shape.

## Track Logic

- The track is a closed loop built from authored control points.
- The control points are scaled by `consts.TrackLengthScale`.
- The centerline is smoothed with Catmull-Rom interpolation.
- The start line comes from the first segment of the generated centerline.
- `track.Track.NearestPoint` finds the closest point on the road.
- `track.Track.IsInsideTrack` checks whether the car is still within the road boundary.
- `track.Track.CrossesStartLine` is used by lap timing.

## Physics

- The model is intentionally arcade-like rather than realistic.
- Acceleration comes from an engine torque curve and automatic gear shifting.
- Steering gets extra help at low speed.
- Sideways motion is strongly damped so the car does not drift much.
- Braking is modeled as a direct force input.
- Off-track resets are handled in the game loop, not the physics model.

## Important Constants

- `consts/car.go` defines car dimensions, steering response, and sprite orientation.
- `consts/physics.go` defines torque, drag, grip, braking, and shift behavior.
- `consts/track.go` defines road width, curb width, and authored track points.
- `consts/camera.go` defines zoom and camera lead distance.
- `consts/window.go` defines the window size and HUD padding.
- `consts/decor.go` defines decoration placement and texture spacing.

## Tests

- `physics/` covers acceleration, braking, steering, shifting, and no-slip behavior.
- `track/` covers track geometry, length, and line-crossing logic.
- `race/` covers lap timing.
- `game/` has focused tests for decoration helpers.

Run:

```bash
go test ./...
```

## Notes For Changes

- If car feel changes, start in `consts/physics.go` and `physics/model.go`.
- If the car looks misaligned, check `consts.CarRenderHeadingOffset` and `game/drawCar`.
- If the HUD layout changes, update `game/drawHUD`.
- If the track shape changes, re-check `track/track.go` and the tests in `track/`.
- If decoration placement changes, re-check `game/decorations.go`.
