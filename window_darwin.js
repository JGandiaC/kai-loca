ObjC.import('Cocoa');
ObjC.import('WebKit');

// A native window with a page inside; the script ends when it is closed.
function run(argv) {
  $.NSProcessInfo.processInfo.processName = 'Loca';
  const app = $.NSApplication.sharedApplication;
  app.setActivationPolicy($.NSApplicationActivationPolicyRegular);
  const icon = $.NSImage.alloc.initWithContentsOfURL($.NSURL.URLWithString(argv[1]));
  if (!icon.isNil()) app.setApplicationIconImage(icon);

  const bar = $.NSMenu.alloc.init, holder = $.NSMenuItem.alloc.init, menu = $.NSMenu.alloc.init;
  menu.addItemWithTitleActionKeyEquivalent('Cerrar ventana', 'performClose:', 'w');
  menu.addItemWithTitleActionKeyEquivalent('Copiar', 'copy:', 'c');
  menu.addItemWithTitleActionKeyEquivalent('Salir de Loca', 'terminate:', 'q');
  holder.submenu = menu;
  bar.addItem(holder);
  app.mainMenu = bar;

  const style = $.NSWindowStyleMaskTitled | $.NSWindowStyleMaskClosable | $.NSWindowStyleMaskMiniaturizable | $.NSWindowStyleMaskResizable;
  const win = $.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer($.NSMakeRect(0, 0, 720, 780), style, $.NSBackingStoreBuffered, false);
  win.title = 'Loca';
  win.releasedWhenClosed = false;
  win.contentMinSize = $.NSMakeSize(360, 420);
  const view = $.WKWebView.alloc.initWithFrameConfiguration($.NSMakeRect(0, 0, 720, 780), $.WKWebViewConfiguration.alloc.init);
  view.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString(argv[0])));
  win.contentView = view;
  win.center;
  win.makeKeyAndOrderFront(null);
  app.activateIgnoringOtherApps(true);
  app.finishLaunching;
  // A window with no loca behind must not stay. The page cannot tell: macOS freezes the ones out of sight.
  ObjC.bindFunction('getppid', ['int', []]);
  const parent = $.getppid();
  while ((win.isVisible || win.isMiniaturized || app.isHidden) && $.getppid() === parent) {
    const event = app.nextEventMatchingMaskUntilDateInModeDequeue($.NSEventMaskAny, $.NSDate.dateWithTimeIntervalSinceNow(3), $.NSDefaultRunLoopMode, true);
    if (!event.isNil()) app.sendEvent(event);
  }
}
