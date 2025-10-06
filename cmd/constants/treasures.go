package constants

import "github.com/rpg-encounter-calculator/cmd/types"

type TreasurePerCR map[int8]map[types.ProgressionSpeed]int

var Treasures = TreasurePerCR{
	1: {
		types.Slow:   170,
		types.Medium: 260,
		types.Fast:   400,
	},
	2: {
		types.Slow:   350,
		types.Medium: 550,
		types.Fast:   800,
	},
	3: {
		types.Slow:   550,
		types.Medium: 800,
		types.Fast:   1200,
	},
	4: {
		types.Slow:   750,
		types.Medium: 1150,
		types.Fast:   1700,
	},
	5: {
		types.Slow:   1000,
		types.Medium: 1550,
		types.Fast:   2300,
	},
	6: {
		types.Slow:   1350,
		types.Medium: 2000,
		types.Fast:   3000,
	},
	7: {
		types.Slow:   1750,
		types.Medium: 2600,
		types.Fast:   3900,
	},
	8: {
		types.Slow:   2200,
		types.Medium: 3350,
		types.Fast:   5000,
	},
	9: {
		types.Slow:   2850,
		types.Medium: 4250,
		types.Fast:   6400,
	},
	10: {
		types.Slow:   3650,
		types.Medium: 5450,
		types.Fast:   8200,
	},
	11: {
		types.Slow:   4650,
		types.Medium: 7000,
		types.Fast:   10500,
	},
	12: {
		types.Slow:   6000,
		types.Medium: 9000,
		types.Fast:   13500,
	},
	13: {
		types.Slow:   7750,
		types.Medium: 11600,
		types.Fast:   17500,
	},
	14: {
		types.Slow:   10000,
		types.Medium: 15000,
		types.Fast:   22000,
	},
	15: {
		types.Slow:   13000,
		types.Medium: 19500,
		types.Fast:   29000,
	},
	16: {
		types.Slow:   16500,
		types.Medium: 25000,
		types.Fast:   38000,
	},
	17: {
		types.Slow:   22000,
		types.Medium: 32000,
		types.Fast:   48000,
	},
	18: {
		types.Slow:   28000,
		types.Medium: 41000,
		types.Fast:   62000,
	},
	19: {
		types.Slow:   35000,
		types.Medium: 53000,
		types.Fast:   79000,
	},
	20: {
		types.Slow:   44000,
		types.Medium: 67000,
		types.Fast:   100000,
	},
}
