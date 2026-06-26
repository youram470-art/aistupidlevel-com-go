// Package aistupidlevelcom exposes metadata for aistupidlevel.com.
package aistupidlevelcom

// SiteInfo describes the public website and local publishing paths.
type SiteInfo struct {
	Name            string
	Domain          string
	Homepage        string
	Documentation   string
	Package         string
	Repository      string
	LocalRepository string
	ContentPath     string
	AppPath         string
	Focus           string
}

const (
	Name            = "AI Stupid Level"
	Domain          = "aistupidlevel.com"
	Homepage        = "https://aistupidlevel.com"
	Documentation   = "https://aistupidlevel.com/docs"
	Package         = "aistupidlevel-com"
	Repository      = "https://github.com/youram470-art/aistupidlevel-com-go"
	LocalRepository = "/Users/mac/Documents/code/aistupidlevel"
	ContentPath     = "content"
	AppPath         = "src/app"
	Focus           = "AI model drift benchmarking, reliability reports, and comparative model evaluation workflows"
)

// Hello returns a small installation check string.
func Hello() string {
	return "hello from aistupidlevel.com"
}

// GetSiteInfo returns metadata for aistupidlevel.com.
func GetSiteInfo() SiteInfo {
	return SiteInfo{
		Name:            Name,
		Domain:          Domain,
		Homepage:        Homepage,
		Documentation:   Documentation,
		Package:         Package,
		Repository:      Repository,
		LocalRepository: LocalRepository,
		ContentPath:     ContentPath,
		AppPath:         AppPath,
		Focus:           Focus,
	}
}
