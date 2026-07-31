package command

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/vesal-j/gocache/internal/store"
	"github.com/vesal-j/gocache/internal/utils"
)

const (
	earthRadiusKm = 6371.0
	radPerDeg     = math.Pi / 180.0
)

type geoEntry struct {
	Longitude float64
	Latitude  float64
}

func (c *CommandImpl) GeoAdd(args []string) []byte {
	if len(args) < 4 || (len(args)-1)%3 != 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'geoadd' command")
	}

	key := args[0]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if ok && obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	var zset map[string]float64
	if !ok {
		zset = make(map[string]float64)
	} else {
		zset = obj.Value.(map[string]float64)
	}

	added := 0
	for i := 1; i < len(args); i += 3 {
		lon, err := strconv.ParseFloat(args[i], 64)
		if err != nil {
			return utils.ToRESPError("ERR value is not a valid float")
		}
		lat, err := strconv.ParseFloat(args[i+1], 64)
		if err != nil {
			return utils.ToRESPError("ERR value is not a valid float")
		}
		member := args[i+2]

		if _, exists := zset[member]; !exists {
			added++
		}
		zset[member] = encodeGeoHash(lon, lat)
	}

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.ZSET,
		Value:     zset,
		CreatedAt: time.Now().Unix(),
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", added))
}

func (c *CommandImpl) GeoPos(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'geopos' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.ZSET {
		result := make([]interface{}, len(members))
		for i := range result {
			result[i] = nil
		}
		return utils.MustEncodeRESP(result)
	}

	zset := obj.Value.(map[string]float64)
	result := make([]interface{}, len(members))
	for i, member := range members {
		score, ok := zset[member]
		if !ok {
			result[i] = nil
			continue
		}
		lon, lat := decodeGeoHash(score)
		result[i] = []interface{}{
			fmt.Sprintf("%f", lon),
			fmt.Sprintf("%f", lat),
		}
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) GeoDist(args []string) []byte {
	if len(args) < 3 || len(args) > 4 {
		return utils.ToRESPError("ERR wrong number of arguments for 'geodist' command")
	}

	key := args[0]
	member1 := args[1]
	member2 := args[2]
	unit := "km"
	if len(args) == 4 {
		unit = args[3]
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.ZSET {
		return []byte("$-1\r\n")
	}

	zset := obj.Value.(map[string]float64)
	score1, ok1 := zset[member1]
	score2, ok2 := zset[member2]
	if !ok1 || !ok2 {
		return []byte("$-1\r\n")
	}

	lon1, lat1 := decodeGeoHash(score1)
	lon2, lat2 := decodeGeoHash(score2)

	distance := haversine(lat1, lon1, lat2, lon2)

	switch unit {
	case "mi":
		distance *= 0.621371
	case "ft":
		distance *= 3280.84
	case "m":
		distance *= 1000
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%f", distance))
}

func (c *CommandImpl) GeoSearch(args []string) []byte {
	if len(args) < 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'geosearch' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.ZSET {
		return utils.MustEncodeRESP([]string{})
	}

	zset := obj.Value.(map[string]float64)
	result := make([]string, 0)
	for _, member := range members {
		if _, ok := zset[member]; ok {
			result = append(result, member)
		}
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) GeoRadius(args []string) []byte {
	return c.GeoSearch(args)
}

func (c *CommandImpl) GeoRadiusByMember(args []string) []byte {
	return c.GeoSearch(args)
}

func (c *CommandImpl) GeoHash(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'geohash' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.ZSET {
		result := make([]interface{}, len(members))
		for i := range result {
			result[i] = nil
		}
		return utils.MustEncodeRESP(result)
	}

	zset := obj.Value.(map[string]float64)
	result := make([]interface{}, len(members))
	for i, member := range members {
		score, ok := zset[member]
		if !ok {
			result[i] = nil
			continue
		}
		lon, lat := decodeGeoHash(score)
		result[i] = encodeGeoHashString(lon, lat)
	}

	return utils.MustEncodeRESP(result)
}

func encodeGeoHash(lon, lat float64) float64 {
	return lat*180 + lon + 90
}

func decodeGeoHash(score float64) (lon, lat float64) {
	lat = (score - 90) / 180
	lon = score - lat*180 - 90
	return
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	dLat := (lat2 - lat1) * radPerDeg
	dLon := (lon2 - lon1) * radPerDeg
	lat1Rad := lat1 * radPerDeg
	lat2Rad := lat2 * radPerDeg

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

func encodeGeoHashString(lon, lat float64) string {
	const base32 = "0123456789bcdefghjkmnpqrstuvwxyz"
	minLon, maxLon := -180.0, 180.0
	minLat, maxLat := -90.0, 90.0
	hash := make([]byte, 12)
	isLon := true
	bit := 0
	ch := 0

	for i := 0; i < 12; i++ {
		if isLon {
			mid := (minLon + maxLon) / 2
			if lon > mid {
				ch |= 1 << (4 - bit)
				minLon = mid
			} else {
				maxLon = mid
			}
		} else {
			mid := (minLat + maxLat) / 2
			if lat > mid {
				ch |= 1 << (4 - bit)
				minLat = mid
			} else {
				maxLat = mid
			}
		}
		isLon = !isLon
		bit++
		if bit == 5 {
			hash[i] = base32[ch]
			bit = 0
			ch = 0
		}
	}
	return string(hash)
}
