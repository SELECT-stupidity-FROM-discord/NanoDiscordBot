package level

import (
	"fmt"
	"strings"

	"github.com/dustin/go-humanize"
)

func (l *Levels) leaderboard(guildID string) (string, error) {
	rows, err := l.db.Query(`SELECT user_id, xp, RANK() OVER (ORDER BY xp DESC) FROM levels WHERE guild_id = ? ORDER BY xp DESC, user_id LIMIT 10`, guildID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	out := strings.Builder{}
	for rows.Next() {
		var user string
		var total, rank int
		if err := rows.Scan(&user, &total, &rank); err != nil {
			return "", err
		}
		level, _, _ := progress(total)
		fmt.Fprintf(&out, "**#%d** <@%s> · level %d · %s XP\n", rank, user, level, humanize.Comma(int64(total)))
	}
	if out.Len() == 0 {
		return "Nobody has earned XP yet.", rows.Err()
	}
	return "### Leaderboard\n" + out.String(), rows.Err()
}
