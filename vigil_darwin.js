ObjC.import('ApplicationServices');
ObjC.import('Foundation');

// Keeps the person present for apps that watch for inactivity, such as Teams: after two minutes
// without input it moves the pointer one pixel and back. It tells loca whether that really works.
function run() {
  const say = (s) => $.NSFileHandle.fileHandleWithStandardOutput.writeData($(s + '\n').dataUsingEncoding($.NSUTF8StringEncoding));
  const idle = () => $.CGEventSourceSecondsSinceLastEventType($.kCGEventSourceStateCombinedSessionState, 0xFFFFFFFF);
  const move = (x, y) => $.CGEventPost($.kCGHIDEventTap, $.CGEventCreateMouseEvent($(), $.kCGEventMouseMoved, $.CGPointMake(x, y), 0));
  $.AXIsProcessTrustedWithOptions($({ AXTrustedCheckOptionPrompt: true }));
  for (let tried = false; ; ) {
    const allowed = $.AXIsProcessTrusted();
    if (allowed && (!tried || idle() > 120)) {
      const at = $.CGEventGetLocation($.CGEventCreate($()));
      move(at.x + 1, at.y);
      delay(0.05);
      move(at.x, at.y);
      delay(0.2);
      tried = true;
    }
    // Writing also ends this script when loca is gone and nobody reads.
    say(allowed && idle() < 180 ? 'yes' : 'no');
    delay(allowed ? 60 : 4);
  }
}
