// Package bookmarks holds saved targets and the rules for classifying them.
package bookmarks

// Bookmark is a saved target: a URL or a file path. Name is what the
// ContentPane shows; Address is what opens.
type Bookmark struct {
	ID      string
	Name    string
	Address string
}
