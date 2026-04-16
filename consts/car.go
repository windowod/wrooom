package consts

import "math"

const (
	// CarWidth is the rendered and physical width of the car.
	CarWidth = TrackWidth / 5
	// CarLength is the rendered and physical length of the car.
	CarLength = CarWidth * 1.75

	// CarMass is the mass used by the simplified physics model.
	CarMass = 1180.0
	// WheelBase is the distance between the front and rear axle centers.
	WheelBase = CarLength * 0.56
	// WheelRadius is the effective wheel radius used for RPM conversion.
	WheelRadius = 0.34

	// MaxSteerAngleDeg is the maximum steering angle at full lock.
	MaxSteerAngleDeg = 40.0
	// SteerGain scales heading change from wheel steer geometry.
	SteerGain = 0.95
	// ArcadeSteerYaw adds extra yaw so the car feels more responsive.
	ArcadeSteerYaw = 1.6
	// TireLateralDamping suppresses sideways motion.
	TireLateralDamping = 5.6
	// TireSlipYawCoupling is a small yaw coupling term from tire slip.
	TireSlipYawCoupling = 0.045
	// LowSpeedSteerBoost increases steering help at low speed.
	LowSpeedSteerBoost = 3.0
	// LowSpeedSteerFadeStart is the speed where the extra steering boost begins to fade.
	LowSpeedSteerFadeStart = 22.0
	// LowSpeedSteerFadeEnd is the speed where low-speed steering assist ends.
	LowSpeedSteerFadeEnd = 125.0
	// CarRenderHeadingOffset rotates the sprite to match the physics heading.
	CarRenderHeadingOffset = math.Pi
)
