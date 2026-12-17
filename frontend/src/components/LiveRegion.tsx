export interface LiveRegionProps {
  /** The text to announce. Changing it announces the new text. */
  message: string;
}

/** A visually hidden polite live region for announcements that have no visible element. */
export function LiveRegion({ message }: LiveRegionProps) {
  return (
    <div role="status" aria-live="polite" aria-atomic="true" className="sr-only">
      {message}
    </div>
  );
}
