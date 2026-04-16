package consts

const (
	// IdleRPM is the minimum engine speed used by the simplified drivetrain.
	IdleRPM = 1200.0
	// RedlineRPM is the maximum engine speed before torque fades out.
	RedlineRPM = 7200.0
	// ShiftUpRPM is the threshold for shifting to a higher gear.
	ShiftUpRPM = 6500.0
	// ShiftDownRPM is the threshold for shifting to a lower gear.
	ShiftDownRPM = 2600.0
	// ShiftCooldown prevents rapid back-to-back gear changes.
	ShiftCooldown = 0.35

	// EngineEfficiency is the drivetrain efficiency after losses.
	EngineEfficiency = 0.97
	// BrakeForceMax is the maximum braking force applied at full brake.
	BrakeForceMax = 9800.0
	// RollingDrag models rolling resistance.
	RollingDrag = 4.0
	// AeroDrag models quadratic air resistance.
	AeroDrag = 0.010
	// LatGripFactor controls how strongly sideways velocity is damped.
	LatGripFactor = 2.45
	// SteerResponse controls how quickly steering affects angular velocity.
	SteerResponse = 2.25

	// FinishArmDistance is the distance used for lap-crossing checks.
	FinishArmDistance = 240.0
)

// GearRatios defines the automatic gearbox ratios from neutral onward.
var GearRatios = []float64{0, 2.20, 2.10, 1.55, 1.22, 1.00, 0.84}

// FinalDrive is the axle ratio applied after the gear ratio.
const FinalDrive = 3.45

// EngineTorquePeak is the peak torque value used by the torque curve.
const EngineTorquePeak = 3300.0
