/** A fill behind a row that tracks its work's percent, dimmed while paused. */
export function RowFill({
  label,
  percent,
  paused,
  className,
}: {
  label: string;
  percent: number;
  paused: boolean;
  className: string;
}) {
  return (
    <div
      // oxlint-disable-next-line jsx-a11y/prefer-tag-over-role -- a native progress can't ease its fill behind a row
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      aria-valuetext={paused ? `${percent}%, paused` : `${percent}%`}
      className={`pointer-events-none absolute flex overflow-hidden ${className}`}
    >
      <div
        className={`h-full bg-btn2 transition-[width,opacity] duration-1000 ease-linear motion-reduce:transition-none ${paused ? "opacity-40" : ""}`}
        style={{ width: `${percent}%` }}
      />
    </div>
  );
}
