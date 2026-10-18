// The dock is `position: fixed`, but mobile browsers already move that edge
// while their toolbars animate. Measuring where the dock actually landed lets us
// correct only the real difference instead of assuming it sits behind the bars.
export function computeDockOffset({
  appliedOffset,
  desiredBottom,
  dockBottom,
}: {
  appliedOffset: number
  desiredBottom: number
  dockBottom: number
}): number {
  // The measured box already includes the transform from the previous frame.
  const nativeBottom = dockBottom - appliedOffset
  return desiredBottom - nativeBottom
}

export function dockDesiredBottom({
  editorBottom,
  viewportBottom,
}: {
  editorBottom: number
  viewportBottom: number
}): number {
  // Follow the visible edge while editing, then leave with the article.
  return Math.min(viewportBottom, editorBottom)
}
