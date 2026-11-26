#import <AppKit/AppKit.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <stdint.h>

extern void mdDefaultChanged(uintptr_t callback, char *message, int cancelled);

char *mdDocumentTypes(const char *plist, size_t length) {
    @autoreleasepool {
        NSData *data = [NSData dataWithBytes:plist length:length];
        NSDictionary *info = [NSPropertyListSerialization propertyListWithData:data
            options:NSPropertyListImmutable format:NULL error:NULL];
        NSArray *types = info[@"CFBundleDocumentTypes"];
        if (!types) return NULL;
        NSData *json = [NSJSONSerialization dataWithJSONObject:types options:0 error:NULL];
        return json ? strndup(json.bytes, json.length) : NULL;
    }
}

char *mdDefaultApp(const char *identifier, int *isMD, char **path) {
    @autoreleasepool {
        UTType *type = [UTType typeWithIdentifier:[NSString stringWithUTF8String:identifier]];
        if (!type) return NULL;
        NSURL *url = [NSWorkspace.sharedWorkspace URLForApplicationToOpenContentType:type];
        if (!url) return NULL;
        NSString *resolved = url.URLByResolvingSymlinksInPath.path;
        *path = strdup(resolved.fileSystemRepresentation);
        *isMD = [resolved isEqualToString:NSBundle.mainBundle.bundleURL.URLByResolvingSymlinksInPath.path];
        NSString *name = [NSFileManager.defaultManager displayNameAtPath:url.path];
        if ([name.pathExtension.lowercaseString isEqualToString:@"app"]) name = name.stringByDeletingPathExtension;
        return strdup(name.UTF8String);
    }
}

void mdSetDefaultApp(const char *identifier, const char *path, uintptr_t callback) {
    @autoreleasepool {
        NSBundle *bundle = *path
            ? [NSBundle bundleWithPath:[NSFileManager.defaultManager stringWithFileSystemRepresentation:path length:strlen(path)]]
            : NSBundle.mainBundle;
        UTType *type = [UTType typeWithIdentifier:[NSString stringWithUTF8String:identifier]];
        if (!type || !bundle.bundleIdentifier) {
            dispatch_async(dispatch_get_main_queue(), ^{
                mdDefaultChanged(callback, "The file type or app is not registered with macOS.", 0);
            });
            return;
        }
        [NSWorkspace.sharedWorkspace setDefaultApplicationAtURL:bundle.bundleURL
            toOpenContentType:type completionHandler:^(NSError *error) {
                dispatch_async(dispatch_get_main_queue(), ^{
                    BOOL cancelled = ([error.domain isEqualToString:NSCocoaErrorDomain] && error.code == NSUserCancelledError)
                        || ([error.domain isEqualToString:NSOSStatusErrorDomain] && error.code == -128);
                    mdDefaultChanged(callback, (char *)error.localizedDescription.UTF8String, cancelled);
                });
            }];
    }
}

void mdSetMoveToActiveSpace(uintptr_t window) {
    NSWindow *win = (NSWindow *)window;
    win.collectionBehavior |= NSWindowCollectionBehaviorMoveToActiveSpace;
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
