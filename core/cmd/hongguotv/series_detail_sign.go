package main

import (
	"net/http"
	"net/url"
	"strconv"
)

const (
	seriesDetailPreloadPath = "/novel/player/multi_video_detail/preload/v1"
	seriesDetailPlayerPath  = "/novel/player/multi_video_detail/player/v1"
	seriesDetailSinglePath  = "/novel/player/video_detail/v1/"
)

// The public series-detail endpoints belong to the player signature family,
// just like video_tab. Both the offline V5/Medusa signer and the generic
// Passport envelope are rejected upstream with HTTP 200 + an empty body, which
// surfaced as "上游响应为空" / "集数加载失败：详情 HTTP 502" and made every
// episode after the first one unreachable.
//
// Same device, same series_id, same payload A/B:
//   player 551 Argus/Ladon -> 200, 81KB full series directory
//   V5 / Passport / unsigned -> 200, 0 bytes
func signSeriesDetailPreload(values url.Values, body []byte, stamp int64) (string, http.Header, error) {
	values.Set("_rticket", strconv.FormatInt(stamp, 10))
	return miniReelSignPlaybackRequest(values, body, stamp, values.Get("device_id"))
}
