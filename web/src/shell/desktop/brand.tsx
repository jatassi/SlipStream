import { Mark } from "../../ui/mark";
import { BrandLink } from "../brand-link";
import { useMarkTransitionName } from "../startup/startup";

/** The logo and name at the top bar's start, where the startup mark lands. */
export function Brand() {
  const markName = useMarkTransitionName();
  return (
    <BrandLink
      to="/"
      aria-label="SlipStream"
      className="flex items-center gap-2 rounded-field text-body tracking-[-0.03em] text-text"
    >
      <Mark
        size={20}
        decorative
        {...(markName === undefined ? {} : { viewTransitionName: markName })}
      />
      <span>
        <span className="font-title">Slip</span>
        <span className="font-body">Stream</span>
      </span>
    </BrandLink>
  );
}
