package tickets

import (
	"strings"
	"time"
)

func FindTargetMatch(
	matches []Match,
	homeTeam string,
	awayTeam string,
	date time.Time,
) (Match, bool) {
	for _, match := range matches {
		if strings.EqualFold(match.HomeTeam, homeTeam) &&
			strings.EqualFold(match.AwayTeam, awayTeam) &&
			match.Date.Equal(date) {
			return match, true
		}
	}
	return Match{}, false
}
