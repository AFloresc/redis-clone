package command

import (
	"strings"

	"github.com/vesal-j/gocache/internal/utils"
)

func (c *CommandImpl) PubSubInfo(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'pubsub' command")
	}

	subcommand := strings.ToUpper(args[0])

	switch subcommand {
	case "CHANNELS":
		pattern := "*"
		if len(args) > 1 {
			pattern = args[1]
		}
		channels := c.PubSub.Channels(pattern)
		return utils.MustEncodeRESP(channels)
	case "NUMSUB":
		return c.PubSubNumSub(args[1:])
	case "NUMPAT":
		return c.PubSubNumpat(args[1:])
	default:
		return utils.ToRESPError("ERR unknown PUBSUB subcommand")
	}
}

func (c *CommandImpl) PUnsubscribe(args []string) []byte {
	return c.Unsubscribe(args)
}
