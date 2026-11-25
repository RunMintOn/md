#import <AppKit/AppKit.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <stdint.h>

extern void mdDefaultChanged(uintptr_t callback, char *message);

char *mdDefaultMarkdownApp(void) {
    @autoreleasepool {
        UTType *type = [UTType typeWithFilenameExtension:@"md"];
        NSURL *url = [NSWorkspace.sharedWorkspace URLForApplicationToOpenContentType:type];
        NSString *name = [[NSFileManager.defaultManager displayNameAtPath:url.path] stringByDeletingPathExtension];
        return name ? strdup(name.UTF8String) : NULL;
    }
}

void mdSetDefaultMarkdownApp(uintptr_t callback) {
    @autoreleasepool {
        UTType *type = [UTType typeWithFilenameExtension:@"md"];
        [NSWorkspace.sharedWorkspace setDefaultApplicationAtURL:NSBundle.mainBundle.bundleURL
            toOpenContentType:type completionHandler:^(NSError *error) {
                dispatch_async(dispatch_get_main_queue(), ^{
                    mdDefaultChanged(callback, (char *)error.localizedDescription.UTF8String);
                });
            }];
    }
}

void mdSetAppearance(int appearance) {
    NSAppearanceName name = appearance == 1 ? NSAppearanceNameAqua : NSAppearanceNameDarkAqua;
    NSApp.appearance = appearance == 0 ? nil : [NSAppearance appearanceNamed:name];
}

void mdLoadDockIcon(void) {
    @autoreleasepool {
        NSURL *url = [NSBundle.mainBundle URLForResource:@"DockIcon" withExtension:@"png"];
        if (!url) return;
        NSImage *icon = [[NSImage alloc] initWithContentsOfURL:url];
        if (icon) {
            icon.size = NSMakeSize(128, 128);
            NSApp.applicationIconImage = icon;
            NSDockTile *tile = NSApp.dockTile;
            NSImageView *view = [[NSImageView alloc] initWithFrame:NSMakeRect(0, 0, tile.size.width, tile.size.height)];
            view.image = icon;
            view.imageScaling = NSImageScaleProportionallyUpOrDown;
            tile.contentView = view;
            [tile display];
            [view release];
        }
        [icon release];
    }
}
