import {
  type HTMLAttributes,
  type KeyboardEvent,
  type ReactElement,
  type ReactNode,
  cloneElement,
} from "react";

import { moveBetweenRows, rowGroup, rowTarget } from "./row-keys";
import "./rows.css";

export function List({ label, children }: { label: string; children: ReactNode }) {
  return (
    <ul
      aria-label={label}
      {...{ [rowGroup]: "" }}
      className="rounded-card bg-panel ring-1 ring-line ring-inset"
    >
      {children}
    </ul>
  );
}

type RowParts = {
  title: ReactNode;
  meta?: ReactNode;
  /** Lines under the row's title and trailing slot, the row's full width, which wrap instead of truncating. */
  detail?: ReactNode;
  leading?: ReactNode;
  trailing?: ReactNode;
  /** The title wraps to a second line instead of truncating, for a title that is the row's whole point. */
  wrap?: boolean;
};

function RowLines({ title, meta, detail, leading, trailing, wrap = false }: RowParts) {
  return (
    <>
      <span className="flex items-center gap-3">
        {leading}
        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span
            className={`${wrap ? "line-clamp-2" : "truncate"} text-(length:--body-size) leading-(--body-line-height) text-text in-data-[density=touch]:text-dialog-title in-data-[density=touch]:font-title`}
          >
            {title}
          </span>
          {meta !== undefined && <span className="truncate text-small text-muted">{meta}</span>}
        </span>
        {trailing !== undefined && <span className="shrink-0 text-muted">{trailing}</span>}
      </span>
      {detail}
    </>
  );
}

type Target = ReactElement<HTMLAttributes<HTMLElement>>;

export function ListRow({
  title,
  meta,
  detail,
  leading,
  trailing,
  wrap = false,
  render,
  opens,
}: RowParts & {
  render?: Target;
  /** The sheet the row opens, which renders where it's placed, so it's kept inside the list item. */
  opens?: ReactNode;
}) {
  const className = `flex w-full flex-col justify-center gap-0.5 rounded-[inherit] px-4 py-2 text-left ${meta === undefined ? "min-h-(--row-height)" : "min-h-(--row-height-two)"} ${render ? "transition-colors duration-350 ease-kit hover:bg-(--row-wash) focus-visible:bg-(--row-wash)" : ""}`;
  const lines = (
    <RowLines
      title={title}
      meta={meta}
      detail={detail}
      leading={leading}
      trailing={trailing}
      wrap={wrap}
    />
  );
  const own = render?.props;
  const row =
    render === undefined ? (
      <div className={className}>{lines}</div>
    ) : (
      cloneElement<HTMLAttributes<HTMLElement> & { [rowTarget]?: string }>(render, {
        [rowTarget]: "",
        className: `${className} ${own?.className ?? ""}`,
        onKeyDown: (event: KeyboardEvent<HTMLElement>) => {
          own?.onKeyDown?.(event);
          moveBetweenRows(event);
        },
        children: lines,
      })
    );
  return (
    <li className="relative first:rounded-t-card last:rounded-b-card not-first:before:absolute not-first:before:inset-x-0 not-first:before:top-0 not-first:before:h-px not-first:before:bg-line in-data-[density=touch]:not-first:before:left-4">
      {row}
      {opens}
    </li>
  );
}
