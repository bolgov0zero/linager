//go:build darwin && cgo

#import <AppKit/AppKit.h>
#import <CoreText/CoreText.h>
#include "permwin_darwin.h"

// The window of the permissions, drawn after the approved mock-up in the two themes of Linager. It is rebuilt whole on
// every change: there is little in it.

static NSColor *lg_hex(uint32_t v, CGFloat a) {
	return [NSColor colorWithSRGBRed:((v >> 16) & 255) / 255.0 green:((v >> 8) & 255) / 255.0 blue:(v & 255) / 255.0 alpha:a];
}

typedef struct {
	uint32_t bg, surface, border, borderh, text, text2, accent, accentfg, ok;
} lg_theme;

// "Milk" and "Graphite", the numbers of app/frontend/src/app.css
static const lg_theme lg_milk = {0xf9f8f5, 0xffffff, 0xe6e3da, 0xd8d4c8, 0x24231f, 0x5b5951, 0x2f6fed, 0xffffff, 0x0e7a4f};
static const lg_theme lg_graphite = {0x1e2024, 0x24262b, 0x2b2d32, 0x454951, 0xeceae8, 0xb2b2af, 0x6f9cff, 0x0e1730, 0x5bd9a3};

@interface LGView : NSView
@property(strong) NSColor *fill;
@property(strong) NSColor *stroke;
@property CGFloat radius;
@end
@implementation LGView
- (BOOL)isFlipped { return YES; }
- (void)drawRect:(NSRect)dirty {
	if (!self.fill && !self.stroke) return;
	NSBezierPath *p = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(self.bounds, 0.5, 0.5) xRadius:self.radius yRadius:self.radius];
	if (self.fill) { [self.fill setFill]; [p fill]; }
	if (self.stroke) { [self.stroke setStroke]; [p stroke]; }
}
@end

// the pixel logo of Linager (web/public/icon.svg), on a grid of 14
@interface LGLogo : LGView
@end
@implementation LGLogo
- (void)drawRect:(NSRect)dirty {
	CGFloat u = self.bounds.size.width / 14.0;
	[lg_hex(0x0f1218, 1) setFill];
	[[NSBezierPath bezierPathWithRoundedRect:self.bounds xRadius:3 * u yRadius:3 * u] fill];
	int white[4][2] = {{2, 3}, {4, 5}, {6, 7}, {4, 9}};
	[lg_hex(0xe6e9ef, 1) setFill];
	for (int i = 0; i < 4; i++) NSRectFill(NSMakeRect(white[i][0] * u, white[i][1] * u, 2 * u, 2 * u));
	[lg_hex(0x7d9cff, 1) setFill];
	NSRectFill(NSMakeRect(8 * u, 10 * u, 4 * u, 2 * u));
}
@end

static void lg_check(NSRect r, NSColor *color, CGFloat width) {
	// the glyph "check" of Lucide, in a square of 24
	CGFloat u = r.size.width / 24.0;
	NSBezierPath *p = [NSBezierPath bezierPath];
	[p moveToPoint:NSMakePoint(r.origin.x + 4 * u, r.origin.y + 12 * u)];
	[p lineToPoint:NSMakePoint(r.origin.x + 9 * u, r.origin.y + 17 * u)];
	[p lineToPoint:NSMakePoint(r.origin.x + 20 * u, r.origin.y + 6 * u)];
	p.lineWidth = width;
	p.lineCapStyle = NSLineCapStyleRound;
	p.lineJoinStyle = NSLineJoinStyleRound;
	[color setStroke];
	[p stroke];
}

// the mark of a row: 0 not allowed, 1 waiting, 2 allowed
@interface LGMark : LGView
@property int state;
@property lg_theme theme;
@end
@implementation LGMark
- (void)drawRect:(NSRect)dirty {
	NSBezierPath *p = [NSBezierPath bezierPathWithOvalInRect:NSInsetRect(self.bounds, 1, 1)];
	p.lineWidth = 2;
	if (self.state == 2) {
		[lg_hex(self.theme.ok, 0.14) setFill];
		[p fill];
		lg_check(NSInsetRect(self.bounds, 6, 6), lg_hex(self.theme.ok, 1), 2.4);
		return;
	}
	if (self.state == 1) {
		CGFloat dash[2] = {4, 3};
		[p setLineDash:dash count:2 phase:0];
		[lg_hex(self.theme.accent, 1) setStroke];
	} else {
		[lg_hex(self.theme.borderh, 1) setStroke];
	}
	[p stroke];
}
@end

@interface LGButton : NSButton
@property(strong) NSColor *fill;
@property(strong) NSColor *stroke;
@property(strong) NSColor *ink;
@property BOOL glyph; // a check mark instead of words
@end
@implementation LGButton
- (void)drawRect:(NSRect)dirty {
	NSBezierPath *p = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(self.bounds, 0.5, 0.5) xRadius:7 yRadius:7];
	if (self.fill) { [self.fill setFill]; [p fill]; }
	if (self.stroke) { [self.stroke setStroke]; [p stroke]; }
	if (self.glyph) {
		lg_check(NSMakeRect(NSMidX(self.bounds) - 9, NSMidY(self.bounds) - 9, 18, 18), self.ink, 2.2);
		return;
	}
	NSDictionary *a = @{NSFontAttributeName: self.font, NSForegroundColorAttributeName: self.ink};
	NSSize s = [self.title sizeWithAttributes:a];
	[self.title drawAtPoint:NSMakePoint((self.bounds.size.width - s.width) / 2, (self.bounds.size.height - s.height) / 2) withAttributes:a];
}
- (void)resetCursorRects {
	if (self.enabled) [self addCursorRect:self.bounds cursor:[NSCursor pointingHandCursor]];
}
@end

@interface LGController : NSObject <NSWindowDelegate>
@property(strong) NSString *exe;
@property(strong) NSDictionary *t;
@property(strong) NSData *regular;
@property(strong) NSData *medium;
@property(strong) NSData *bold;
@property(strong) NSWindow *window;
@property(strong) NSTimer *timer;
@property BOOL screen, input, disk, dark, copied, probing;
@property int waiting;
@end

@implementation LGController

- (lg_theme)theme { return self.dark ? lg_graphite : lg_milk; }

- (NSFont *)font:(NSData *)data size:(CGFloat)size {
	CTFontDescriptorRef d = CTFontManagerCreateFontDescriptorFromData((__bridge CFDataRef)data);
	if (!d) return [NSFont systemFontOfSize:size];
	CTFontRef f = CTFontCreateWithFontDescriptor(d, size, NULL);
	CFRelease(d);
	return f ? (__bridge_transfer NSFont *)f : [NSFont systemFontOfSize:size];
}

// label puts a text into parent and returns the height it takes in the width given.
- (CGFloat)label:(NSString *)s font:(NSFont *)font color:(NSColor *)color at:(NSPoint)at width:(CGFloat)width in:(NSView *)parent {
	NSTextField *f = [NSTextField wrappingLabelWithString:s];
	f.font = font;
	f.textColor = color;
	f.selectable = NO;
	CGFloat h = ceil([f.cell cellSizeForBounds:NSMakeRect(0, 0, width, 1000)].height);
	f.frame = NSMakeRect(at.x, at.y, width, h);
	[parent addSubview:f];
	return h;
}

- (LGButton *)button:(NSString *)title frame:(NSRect)r action:(SEL)action tag:(NSInteger)tag in:(NSView *)parent {
	LGButton *b = [[LGButton alloc] initWithFrame:r];
	b.title = title;
	b.bordered = NO;
	b.font = [self font:self.medium size:13];
	b.target = self;
	b.action = action;
	b.tag = tag;
	lg_theme c = [self theme];
	b.fill = lg_hex(c.surface, 1);
	b.stroke = lg_hex(c.borderh, 1);
	b.ink = lg_hex(c.text, 1);
	[b setAccessibilityLabel:title];
	[parent addSubview:b];
	return b;
}

- (NSView *)build {
	lg_theme c = [self theme];
	BOOL done = self.screen && self.input;
	const CGFloat W = 640;
	LGView *root = [[LGView alloc] initWithFrame:NSMakeRect(0, 0, W, 10)];
	root.fill = lg_hex(c.bg, 1);

	LGLogo *logo = [[LGLogo alloc] initWithFrame:NSMakeRect(24, 22, 56, 56)];
	[root addSubview:logo];
	CGFloat y = 22;
	y += [self label:self.t[done ? @"headingDone" : @"heading"] font:[self font:self.bold size:20] color:lg_hex(c.text, 1) at:NSMakePoint(96, y) width:W - 120 in:root] + 4;
	y += [self label:self.t[done ? @"introDone" : @"intro"] font:[self font:self.regular size:14] color:lg_hex(c.text2, 1) at:NSMakePoint(96, y) width:W - 120 in:root];
	y = MAX(y, 78) + 16;

	NSArray *ids = @[@"screen", @"input", @"disk"];
	BOOL on[3] = {self.screen, self.input, self.disk};
	for (int i = 0; i < 3; i++) {
		BOOL optional = i == 2;
		BOOL wait = !on[i] && self.waiting == i;
		LGView *row = [[LGView alloc] initWithFrame:NSMakeRect(24, y, W - 48, 70)];
		row.fill = lg_hex(c.surface, 1);
		row.stroke = lg_hex(c.border, 1);
		row.radius = 10;
		[root addSubview:row];

		LGMark *mark = [[LGMark alloc] initWithFrame:NSMakeRect(14, 21, 28, 28)];
		mark.theme = c;
		mark.state = on[i] ? 2 : wait ? 1 : 0;
		[mark setAccessibilityElement:YES];
		[mark setAccessibilityRole:NSAccessibilityImageRole];
		[mark setAccessibilityLabel:self.t[on[i] ? @"allowed" : wait ? @"waiting" : @"off"]];
		[row addSubview:mark];

		NSFont *tf = [self font:self.medium size:15];
		NSString *name = self.t[ids[i]];
		CGFloat nw = ceil([name sizeWithAttributes:@{NSFontAttributeName: tf}].width) + 6;
		[self label:name font:tf color:lg_hex(c.text, 1) at:NSMakePoint(56, 13) width:nw in:row];
		if (optional) {
			NSFont *of = [self font:self.regular size:11];
			NSString *o = self.t[@"optional"];
			CGFloat ow = ceil([o sizeWithAttributes:@{NSFontAttributeName: of}].width) + 18;
			LGView *badge = [[LGView alloc] initWithFrame:NSMakeRect(56 + nw + 6, 14, ow, 18)];
			badge.stroke = lg_hex(c.borderh, 1);
			badge.radius = 9;
			[row addSubview:badge];
			[self label:o font:of color:lg_hex(c.text2, 1) at:NSMakePoint(7, 2) width:ow - 10 in:badge];
		}
		CGFloat about = [self label:self.t[[ids[i] stringByAppendingString:@"About"]] font:[self font:self.regular size:13] color:lg_hex(c.text2, 1) at:NSMakePoint(56, 38) width:W - 48 - 56 - 174 in:row];
		CGFloat top = MAX(70, 38 + about + 12); // the row of a text of two lines is taller

		if (on[i]) {
			NSFont *af = [self font:self.medium size:13];
			CGFloat aw = ceil([self.t[@"allowed"] sizeWithAttributes:@{NSFontAttributeName: af}].width) + 8;
			[self label:self.t[@"allowed"] font:af color:lg_hex(c.ok, 1) at:NSMakePoint(W - 48 - 18 - aw, 26) width:aw in:row];
		} else {
			LGButton *b = [self button:self.t[@"open"] frame:NSMakeRect(W - 48 - 14 - 150, 17, 150, 36) action:@selector(openSettings:) tag:i in:row];
			if (!optional && !wait) {
				b.fill = lg_hex(c.accent, 1);
				b.stroke = lg_hex(c.accent, 1);
				b.ink = lg_hex(c.accentfg, 1);
			}
		}

		CGFloat rh = top;
		if (wait) {
			LGView *hint = [[LGView alloc] initWithFrame:NSMakeRect(56, top - 4, W - 48 - 70, 10)];
			hint.fill = lg_hex(c.accent, 0.12);
			hint.radius = 8;
			[row addSubview:hint];
			CGFloat w = hint.frame.size.width - 24, hy = 10;
			NSString *first = self.t[@"toggle"];
			if (i == 0) first = [NSString stringWithFormat:@"%@ %@", first, self.t[@"restart"]];
			hy += [self label:first font:[self font:self.regular size:13] color:lg_hex(c.text, 1) at:NSMakePoint(12, hy) width:w in:hint] + 4;
			hy += [self label:self.t[@"missing"] font:[self font:self.regular size:13] color:lg_hex(c.text2, 1) at:NSMakePoint(12, hy) width:w in:hint] + 6;
			NSFont *mono = [NSFont monospacedSystemFontOfSize:12 weight:NSFontWeightRegular];
			CGFloat pw = ceil([self.exe sizeWithAttributes:@{NSFontAttributeName: mono}].width) + 8;
			pw = MIN(pw, w - 120);
			[self label:self.exe font:mono color:lg_hex(c.text, 1) at:NSMakePoint(12, hy + 5) width:pw in:hint];
			[self button:self.t[self.copied ? @"copied" : @"copy"] frame:NSMakeRect(12 + pw + 8, hy, 104, 26) action:@selector(copyPath:) tag:0 in:hint];
			hy += 26 + 10;
			hint.frame = NSMakeRect(56, top - 4, hint.frame.size.width, hy);
			rh = top - 4 + hy + 12;
		}
		row.frame = NSMakeRect(24, y, W - 48, rh);
		y += rh + 10;
	}

	y += 6;
	[self label:self.t[done ? @"footerDone" : @"footer"] font:[self font:self.regular size:12.5] color:lg_hex(c.text2, 1) at:NSMakePoint(24, y + 9) width:360 in:root];
	LGButton *ok = [self button:@"" frame:NSMakeRect(W - 24 - 56, y, 56, 36) action:@selector(finish:) tag:0 in:root];
	ok.glyph = YES;
	ok.enabled = done;
	[ok setAccessibilityLabel:self.t[@"done"]];
	ok.fill = lg_hex(done ? c.accent : c.surface, 1);
	ok.stroke = lg_hex(done ? c.accent : c.border, 1);
	ok.ink = lg_hex(done ? c.accentfg : c.borderh, 1);
	if (done) {
		ok.keyEquivalent = @"\r";
	} else {
		LGButton *later = [self button:self.t[@"later"] frame:NSMakeRect(W - 24 - 56 - 12 - 90, y, 90, 36) action:@selector(finish:) tag:0 in:root];
		later.fill = nil;
		later.stroke = nil;
		later.ink = lg_hex(c.text2, 1);
		later.keyEquivalent = @"\033";
	}
	y += 36 + 20;
	root.frame = NSMakeRect(0, 0, W, y);
	return root;
}

- (void)render {
	if (!self.window) return;
	NSView *v = [self build];
	NSRect frame = [self.window frameRectForContentRect:NSMakeRect(0, 0, v.frame.size.width, v.frame.size.height)];
	// the window grows downwards: its title bar stays where it is
	frame.origin = NSMakePoint(self.window.frame.origin.x, NSMaxY(self.window.frame) - frame.size.height);
	self.window.contentView = v;
	[self.window setFrame:frame display:YES];
}

// probe asks a new process: a running one does not always learn that a permission was switched on.
- (void)probe:(NSString *)request {
	if (self.probing && !request) return;
	self.probing = YES;
	NSString *exe = self.exe;
	dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY, 0), ^{
		NSTask *task = [[NSTask alloc] init];
		task.executableURL = [NSURL fileURLWithPath:exe];
		task.arguments = request ? @[@"agent", @"permissions-probe", @"--request", request] : @[@"agent", @"permissions-probe"];
		NSPipe *pipe = [NSPipe pipe];
		task.standardOutput = pipe;
		NSDictionary *state = nil;
		if ([task launchAndReturnError:nil]) {
			NSData *out = [pipe.fileHandleForReading readDataToEndOfFile];
			[task waitUntilExit];
			if (out.length) state = [NSJSONSerialization JSONObjectWithData:out options:0 error:nil];
		}
		dispatch_async(dispatch_get_main_queue(), ^{
			self.probing = NO;
			if (![state isKindOfClass:[NSDictionary class]]) return;
			BOOL screen = [state[@"screen"] boolValue], input = [state[@"input"] boolValue], disk = [state[@"disk"] boolValue];
			if (screen == self.screen && input == self.input && disk == self.disk) return;
			self.screen = screen;
			self.input = input;
			self.disk = disk;
			[self render];
		});
	});
}

- (void)openSettings:(NSButton *)sender {
	NSArray *panes = @[@"Privacy_ScreenCapture", @"Privacy_Accessibility", @"Privacy_AllFiles"];
	NSArray *requests = @[@"screen", @"input"];
	self.waiting = (int)sender.tag;
	self.copied = NO;
	// asking puts linager into the list of the pane, so there is only a switch to turn
	if (sender.tag < 2) [self probe:requests[sender.tag]];
	NSString *url = [@"x-apple.systempreferences:com.apple.preference.security?" stringByAppendingString:panes[sender.tag]];
	[[NSWorkspace sharedWorkspace] openURL:[NSURL URLWithString:url]];
	[self render];
}

- (void)copyPath:(id)sender {
	[[NSPasteboard generalPasteboard] clearContents];
	[[NSPasteboard generalPasteboard] setString:self.exe forType:NSPasteboardTypeString];
	self.copied = YES;
	[self render];
}

- (void)finish:(id)sender { [NSApp terminate:nil]; }
- (void)windowWillClose:(NSNotification *)n { [NSApp terminate:nil]; }
- (void)tick:(NSTimer *)t { [self probe:nil]; }

@end

void lg_permwin(const char *exe, const char *texts, const void *regular, int nregular, const void *medium, int nmedium,
	const void *bold, int nbold, const char *snapshot, int dark, int screen, int input, int disk, int waiting) {
	@autoreleasepool {
		[NSApplication sharedApplication];
		NSData *json = [[NSString stringWithUTF8String:texts] dataUsingEncoding:NSUTF8StringEncoding];
		NSDictionary *all = [NSJSONSerialization JSONObjectWithData:json options:0 error:nil];
		BOOL ru = [[[NSLocale preferredLanguages] firstObject] hasPrefix:@"ru"];

		static LGController *c; // lives as long as the window
		c = [[LGController alloc] init];
		c.exe = [NSString stringWithUTF8String:exe];
		c.t = all[ru ? @"ru" : @"en"];
		c.regular = [NSData dataWithBytes:regular length:nregular];
		c.medium = [NSData dataWithBytes:medium length:nmedium];
		c.bold = [NSData dataWithBytes:bold length:nbold];
		c.screen = screen != 0;
		c.input = input != 0;
		c.disk = disk != 0;
		c.waiting = waiting;

		NSString *shot = [NSString stringWithUTF8String:snapshot];
		if (shot.length) {
			c.dark = dark != 0;
			NSView *v = [c build];
			v.appearance = [NSAppearance appearanceNamed:c.dark ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua];
			NSBitmapImageRep *rep = [v bitmapImageRepForCachingDisplayInRect:v.bounds];
			[v cacheDisplayInRect:v.bounds toBitmapImageRep:rep];
			[[rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}] writeToFile:shot atomically:YES];
			return;
		}

		NSString *match = [NSApp.effectiveAppearance bestMatchFromAppearancesWithNames:@[NSAppearanceNameAqua, NSAppearanceNameDarkAqua]];
		c.dark = [match isEqualToString:NSAppearanceNameDarkAqua];
		[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
		c.window = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 640, 480)
			styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable | NSWindowStyleMaskMiniaturizable
			backing:NSBackingStoreBuffered defer:NO];
		c.window.title = c.t[@"title"];
		c.window.releasedWhenClosed = NO;
		c.window.delegate = c;
		c.window.appearance = [NSAppearance appearanceNamed:c.dark ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua];
		[c render];
		[c.window center];
		[c.window makeKeyAndOrderFront:nil];
		[NSApp activateIgnoringOtherApps:YES];
		c.timer = [NSTimer scheduledTimerWithTimeInterval:2 target:c selector:@selector(tick:) userInfo:nil repeats:YES];
		[c probe:nil];
		[NSApp run];
	}
}
