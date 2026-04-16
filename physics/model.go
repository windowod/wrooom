package physics

import (
	"math"

	"wroooom/consts"
	"wroooom/geom"
)

type Controls struct {
	Throttle float64
	Brake    float64
	Steer    float64
}

type State struct {
	Position        geom.Vec2
	Velocity        geom.Vec2
	Heading         float64
	AngularVelocity float64
	EngineRPM       float64
	Gear            int
	ShiftTimer      float64
}

type Model struct {
	Mass             float64
	WheelBase        float64
	WheelRadius      float64
	MaxSteerAngle    float64
	ShiftUpRPM       float64
	ShiftDownRPM     float64
	RedlineRPM       float64
	IdleRPM          float64
	BrakeForceMax    float64
	RollingDrag      float64
	AeroDrag         float64
	LatGripFactor    float64
	SteerResponse    float64
	EngineEfficiency float64
	FinalDrive       float64
	GearRatios       []float64
}

func NewModel() Model {
	return Model{
		Mass:             consts.CarMass,
		WheelBase:        consts.WheelBase,
		WheelRadius:      consts.WheelRadius,
		MaxSteerAngle:    consts.MaxSteerAngleDeg * math.Pi / 180,
		ShiftUpRPM:       consts.ShiftUpRPM,
		ShiftDownRPM:     consts.ShiftDownRPM,
		RedlineRPM:       consts.RedlineRPM,
		IdleRPM:          consts.IdleRPM,
		BrakeForceMax:    consts.BrakeForceMax,
		RollingDrag:      consts.RollingDrag,
		AeroDrag:         consts.AeroDrag,
		LatGripFactor:    consts.LatGripFactor,
		SteerResponse:    consts.SteerResponse,
		EngineEfficiency: consts.EngineEfficiency,
		FinalDrive:       consts.FinalDrive,
		GearRatios:       append([]float64(nil), consts.GearRatios...),
	}
}

func NewState(position geom.Vec2, heading float64) State {
	return State{
		Position:  position,
		Heading:   heading,
		EngineRPM: consts.IdleRPM,
		Gear:      1,
	}
}

func (m Model) Step(state State, controls Controls, dt float64) State {
	if dt <= 0 {
		return state
	}
	throttle := geom.Clamp(controls.Throttle, 0, 1)
	brake := geom.Clamp(controls.Brake, 0, 1)
	steerInput := geom.Clamp(controls.Steer, -1, 1)

	forward := geom.FromAngle(state.Heading)
	right := forward.PerpRight()
	longVel := state.Velocity.Dot(forward)
	latVel := state.Velocity.Dot(right)
	speed := state.Velocity.Length()

	gear := state.Gear
	if gear < 1 {
		gear = 1
	}
	if gear >= len(m.GearRatios) {
		gear = len(m.GearRatios) - 1
	}

	desiredRPM := m.IdleRPM + math.Abs(longVel)/(2*math.Pi*m.WheelRadius)*60*m.GearRatios[gear]*m.FinalDrive
	if desiredRPM < m.IdleRPM {
		desiredRPM = m.IdleRPM
	}
	if desiredRPM > m.RedlineRPM {
		desiredRPM = m.RedlineRPM
	}

	state.ShiftTimer -= dt
	if state.ShiftTimer < 0 {
		state.ShiftTimer = 0
	}
	if state.ShiftTimer == 0 {
		if desiredRPM > m.ShiftUpRPM && gear < len(m.GearRatios)-1 {
			gear++
			state.ShiftTimer = consts.ShiftCooldown
		} else if desiredRPM < m.ShiftDownRPM && gear > 1 {
			gear--
			state.ShiftTimer = consts.ShiftCooldown
		}
	}
	state.Gear = gear
	state.EngineRPM = desiredRPM

	torque := engineTorqueCurve(desiredRPM) * throttle
	if brake > 0 {
		torque *= 1 - 0.6*brake
	}
	driveForce := torque * m.GearRatios[gear] * m.FinalDrive * m.EngineEfficiency / m.WheelRadius
	if throttle == 0 && longVel > 0 {
		driveForce *= 0.24
	}
	if throttle == 0 && longVel < 0 {
		driveForce *= 0.34
	}

	tractionLimit := m.Mass * m.LatGripFactor * 18.0
	brakeForce := brake * m.BrakeForceMax
	longForce := driveForce - brakeForce
	longForce -= m.RollingDrag * longVel
	longForce -= m.AeroDrag * speed * speed * sign(longVel)
	longForce = geom.Clamp(longForce, -tractionLimit, tractionLimit)

	steerAngle := steerInput * m.MaxSteerAngle
	steerAssist := lowSpeedSteerAssist(speed)
	yawFromSteer := 0.0
	if math.Abs(m.WheelBase) > 0.001 {
		yawFromSteer = (longVel / m.WheelBase) * math.Tan(steerAngle) * consts.SteerGain * steerAssist
	}
	yawFromSteer += steerInput * consts.ArcadeSteerYaw * steerAssist
	lateralDamping := -latVel * m.LatGripFactor * consts.TireLateralDamping * steerAssist
	lateralDamping = geom.Clamp(lateralDamping, -tractionLimit, tractionLimit)

	longAccel := longForce / m.Mass
	latAccel := lateralDamping / m.Mass

	state.AngularVelocity += (yawFromSteer - state.AngularVelocity*2.15) * m.SteerResponse * dt
	state.Heading += state.AngularVelocity * dt

	accel := forward.Scale(longAccel).Add(right.Scale(latAccel))
	state.Velocity = state.Velocity.Add(accel.Scale(dt))
	longVelAfter := state.Velocity.Dot(forward)
	state.Velocity = forward.Scale(longVelAfter)

	drag := state.Velocity.Scale(geom.Clamp(0.012+speed*0.00008, 0.012, 0.09) * dt)
	state.Velocity = state.Velocity.Sub(drag)
	state.Position = state.Position.Add(state.Velocity.Scale(dt))

	if speed < 0.1 && throttle == 0 && brake > 0 {
		state.Velocity = geom.Vec2{}
		state.AngularVelocity = 0
	}
	return state
}

func engineTorqueCurve(rpm float64) float64 {
	r := geom.Clamp(rpm, consts.IdleRPM, consts.RedlineRPM)
	switch {
	case r < 1800:
		return consts.EngineTorquePeak * (0.42 + (r-consts.IdleRPM)/(1800-consts.IdleRPM)*0.24)
	case r < 3200:
		return consts.EngineTorquePeak * (0.66 + (r-1800)/(3200-1800)*0.18)
	case r < 4800:
		return consts.EngineTorquePeak * (0.84 + (r-3200)/(4800-3200)*0.16)
	case r < 6200:
		return consts.EngineTorquePeak * (1.0 - (r-4800)/(6200-4800)*0.08)
	default:
		return consts.EngineTorquePeak * (0.92 - (r-6200)/(consts.RedlineRPM-6200)*0.24)
	}
}

func sign(v float64) float64 {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	default:
		return 0
	}
}

func lowSpeedSteerAssist(speed float64) float64 {
	if speed <= consts.LowSpeedSteerFadeStart {
		return consts.LowSpeedSteerBoost
	}
	if speed >= consts.LowSpeedSteerFadeEnd {
		return 1
	}
	t := (speed - consts.LowSpeedSteerFadeStart) / (consts.LowSpeedSteerFadeEnd - consts.LowSpeedSteerFadeStart)
	return consts.LowSpeedSteerBoost + (1-consts.LowSpeedSteerBoost)*t
}
