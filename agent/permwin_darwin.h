//go:build darwin && cgo

// The window of the permissions (permwin_darwin.m). texts is JSON: {"ru": {...}, "en": {...}}. With snapshot set the
// window is not shown: its content is drawn into that PNG file in the given state (for looking at it while developing).
void lg_permwin(const char *exe, const char *texts, const void *regular, int nregular, const void *medium, int nmedium,
	const void *bold, int nbold, const char *snapshot, int dark, int screen, int input, int disk, int waiting);
