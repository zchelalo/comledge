// The dock is `position: fixed`, so the browser already keeps it at the visible
// edge while its toolbars animate. We only intervene once the editor ends and the
// dock must leave with the article, which is what this clamp decides.
export function computeDockClamp({
  appliedOffset,
  dockBottom,
  editorBottom,
  tolerance = 1,
}: {
  appliedOffset: number
  dockBottom: number
  editorBottom: number
  tolerance?: number
}): { clamped: boolean; offset: number } {
  // The measured box already includes the transform from the previous frame.
  const nativeBottom = dockBottom - appliedOffset
  if (editorBottom >= nativeBottom - tolerance) {
    return { clamped: false, offset: 0 }
  }
  return { clamped: true, offset: editorBottom - nativeBottom }
}
