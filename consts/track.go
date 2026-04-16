package consts

import "wroooom/geom"

const (
	// TrackWidth is the drivable road width used to derive the boundaries.
	TrackWidth = 126.0
	// CurbWidth is the screen-space curb stroke width.
	CurbWidth = 14.0
	// TrackHalfWidth is half of the road width.
	TrackHalfWidth = TrackWidth / 2
	// CurbStripeWidth is the width used for curb stripe details.
	CurbStripeWidth = 18.0
	// TrackLengthScale scales the authored control points into the final track size.
	TrackLengthScale = 3.0
)

// AsphaltColor is the base fill color for the road surface.
var AsphaltColor = [4]uint8{52, 54, 58, 255}

// AsphaltEdgeColor is the edge tint used for the road surface.
var AsphaltEdgeColor = [4]uint8{72, 74, 79, 255}

// DefaultTrackControlPoints define the authored shape of the track centerline.
var DefaultTrackControlPoints = []geom.Vec2{
	{X: 160, Y: 550},
	{X: 230, Y: 575},
	{X: 315, Y: 552},
	{X: 365, Y: 490},
	{X: 405, Y: 425},
	{X: 455, Y: 435},
	{X: 490, Y: 485},
	{X: 530, Y: 535},
	{X: 585, Y: 560},
	{X: 650, Y: 555},
	{X: 715, Y: 535},
	{X: 780, Y: 500},
	{X: 845, Y: 460},
	{X: 900, Y: 430},
	{X: 935, Y: 390},
	{X: 930, Y: 340},
	{X: 905, Y: 300},
	{X: 865, Y: 270},
	{X: 825, Y: 235},
	{X: 790, Y: 205},
	{X: 740, Y: 205},
	{X: 695, Y: 225},
	{X: 670, Y: 265},
	{X: 645, Y: 315},
	{X: 615, Y: 330},
	{X: 575, Y: 310},
	{X: 545, Y: 270},
	{X: 510, Y: 230},
	{X: 470, Y: 200},
	{X: 425, Y: 180},
	{X: 370, Y: 170},
	{X: 315, Y: 180},
	{X: 265, Y: 205},
	{X: 220, Y: 245},
	{X: 185, Y: 295},
	{X: 160, Y: 350},
	{X: 150, Y: 410},
	{X: 150, Y: 470},
	{X: 155, Y: 515},
}
