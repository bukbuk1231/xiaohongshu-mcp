package xiaohongshu

import (
	"os"
	"strings"
)

const defaultSiteDomain = "rednote.com"

// siteDomain 返回主站根域名，默认 rednote.com，可通过环境变量 XHS_DOMAIN 覆盖（例如 xiaohongshu.com）。
func siteDomain() string {
	if d := strings.TrimSpace(os.Getenv("XHS_DOMAIN")); d != "" {
		return strings.TrimPrefix(strings.ToLower(d), "www.")
	}
	return defaultSiteDomain
}

func webBaseURL() string {
	return "https://www." + siteDomain()
}

func creatorBaseHost() string {
	return "creator." + siteDomain()
}

func creatorBaseURL() string {
	return "https://" + creatorBaseHost()
}

// isSiteHost 判断 host 是否属于小红书/rednote 站点域名（同时兼容主站与海外域名）。
func isSiteHost(host string) bool {
	h := strings.ToLower(host)
	for _, root := range []string{"xiaohongshu.com", "rednote.com", siteDomain()} {
		if h == root || strings.HasSuffix(h, "."+root) {
			return true
		}
	}
	return false
}

// isSiteSubdomain 判断 host 是否属于小红书/rednote 的子域名（如 so./edith.）。
func isSiteSubdomain(host string) bool {
	h := strings.ToLower(host)
	for _, root := range []string{"xiaohongshu.com", "rednote.com", siteDomain()} {
		if strings.HasSuffix(h, "."+root) {
			return true
		}
	}
	return false
}

// isCreatorHost 判断 host 是否是创作者中心域名（兼容 creator.xiaohongshu.com 与 creator.rednote.com）。
func isCreatorHost(host string) bool {
	h := strings.ToLower(host)
	return h == "creator.xiaohongshu.com" || h == "creator.rednote.com" || h == creatorBaseHost()
}
