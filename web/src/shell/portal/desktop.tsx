import { Link } from "@tanstack/react-router";
import { type ReactNode, useCallback, useState } from "react";

import { Wordmark } from "../../ui/wordmark";
import { BrandLink } from "../brand-link";
import { ConnectionLine } from "../connection-line";
import { portalNav } from "../nav";
import { barGlass } from "../phone/nav-bar";
import { AccountMenu } from "./account-menu";

export function PortalDesktop({ children }: { children: ReactNode }) {
  const [glass, setGlass] = useState(false);
  const sentinel = useCallback((element: HTMLElement) => {
    const observer = new IntersectionObserver((entries) => {
      setGlass(entries.at(-1)?.isIntersecting === false);
    });
    observer.observe(element);
    return () => {
      observer.disconnect();
    };
  }, []);
  return (
    <div className="relative [--gutter:clamp(24px,3.6vw,56px)]">
      <span ref={sentinel} aria-hidden="true" className="absolute top-6 left-0 h-px w-px" />
      <TopNav glass={glass} />
      <main
        data-role="panel"
        className="mx-inset mt-16 mb-inset rounded-surface px-(--gutter) pt-6 pb-30 [view-transition-name:content]"
      >
        {children}
      </main>
    </div>
  );
}

function TopNav({ glass }: { glass: boolean }) {
  return (
    <header
      className={`fixed inset-x-0 top-0 z-20 flex h-16 items-center gap-8 px-(--gutter) transition-[background-color,box-shadow] duration-(--t-state) [view-transition-name:top-bar] ${glass ? barGlass : ""}`}
    >
      <BrandLink to="/portal" aria-label="SlipStream" className="rounded-field text-[19px]">
        <Wordmark />
      </BrandLink>
      <nav aria-label="Portal" className="min-w-0 flex-1">
        <ul className="flex items-center gap-1">
          {portalNav.map((row) => (
            <li key={row.id}>
              <Link
                to={row.to}
                activeOptions={{ exact: true }}
                className="flex h-10 items-center rounded-pill px-4 text-body text-muted transition-colors duration-(--t-state) hover:bg-btn2 hover:text-text aria-[current=page]:bg-btn2h aria-[current=page]:font-strong aria-[current=page]:text-text"
              >
                {row.label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
      <ConnectionLine />
      <AccountMenu />
    </header>
  );
}
