package consts

const (
	// AsphaltTextureStep controls the spacing of asphalt speckles.
	AsphaltTextureStep = 18.0
	// AsphaltTextureStreakStep controls the spacing of darker streaks.
	AsphaltTextureStreakStep = 42.0
	// AsphaltTextureSpeckleMin is the minimum speckle size.
	AsphaltTextureSpeckleMin = 0.7
	// AsphaltTextureSpeckleMax is the maximum speckle size.
	AsphaltTextureSpeckleMax = 2.2

	// TreeClusterSpacing is the approximate spacing between tree clusters.
	TreeClusterSpacing = 170.0
	// TreeClusterJitter adds variation to tree cluster spacing.
	TreeClusterJitter = 48.0
	// TreeOffsetBase is the minimum offset of trees from the track.
	TreeOffsetBase = 92.0
	// TreeOffsetJitter adds random variation to tree placement offset.
	TreeOffsetJitter = 46.0
	// TreeCanopyRadius is the canopy radius used for tree sizing.
	TreeCanopyRadius = 14.0
	// TreeCanopyHeight is the canopy height used for tree sizing.
	TreeCanopyHeight = 22.0
	// TreeTrunkWidth is the trunk width used for tree sizing.
	TreeTrunkWidth = 5.0
	// TreeTrunkHeight is the trunk height used for tree sizing.
	TreeTrunkHeight = 12.0

	// GrandstandMinRunSegments is the minimum straight length for a grandstand.
	GrandstandMinRunSegments = 9
	// GrandstandBaseOffset is the base offset from the track to a grandstand.
	GrandstandBaseOffset = 108.0
	// GrandstandDepth is the nominal depth of a grandstand sprite.
	GrandstandDepth = 54.0
	// GrandstandWidth is the nominal width of a grandstand sprite.
	GrandstandWidth = 170.0
	// GrandstandRowSpacing controls spacing between rows in the grandstand art.
	GrandstandRowSpacing = 8.5
	// GrandstandRowCount is the baseline number of rows in a grandstand.
	GrandstandRowCount = 6
)
