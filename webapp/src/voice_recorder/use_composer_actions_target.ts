import { type RefObject, useEffect, useState } from "react";

function findComposerActionsTarget(editorCell: HTMLElement) {
  const sendButton = editorCell.querySelector<HTMLElement>(
    '[data-testid="SendMessageButton"]',
  );
  const target = sendButton?.parentElement?.parentElement;
  return target instanceof HTMLElement ? target : null;
}

export function useComposerActionsTarget(
  anchorRef: RefObject<HTMLElement | null>,
) {
  const [target, setTarget] = useState<HTMLElement | null>(null);

  useEffect(() => {
    const root = anchorRef.current?.closest<HTMLElement>(
      "#advancedTextEditorCell",
    );
    if (!root) return;
    const updateTarget = () => setTarget(findComposerActionsTarget(root));
    updateTarget();
    const observer = new MutationObserver(updateTarget);
    observer.observe(root, { childList: true, subtree: true });
    return () => observer.disconnect();
  }, [anchorRef]);

  return target;
}
