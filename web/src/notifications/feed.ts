import type {
  InfiniteData,
  QueryClient,
  QueryKey,
  UseQueryOptions,
  UseSuspenseInfiniteQueryOptions,
  UseSuspenseQueryOptions,
} from "@tanstack/react-query";
import type { ReactNode } from "react";

export type FeedLink =
  | { readonly kind: "page"; readonly href: string }
  | { readonly kind: "app"; readonly to: string };

export type FeedRowView = {
  readonly seq: number;
  readonly at: string;
  readonly title: string;
  readonly line: string;
  readonly link: FeedLink | null;
  readonly unread: boolean;
};

export type FeedPage = { readonly rows: readonly FeedRowView[]; readonly before: number | null };

/** What a list answer must hold for the bell to read its count. */
export type Counted = { readonly unread: number | null };

/** One list of notifications the bell shows: the Admin's or a Member's. */
export type Feed = {
  readonly unread: UseQueryOptions<Counted, Error, number>;
  readonly pages: UseSuspenseInfiniteQueryOptions<
    FeedPage,
    Error,
    InfiniteData<FeedPage>,
    QueryKey,
    number | null
  >;
  /** Posts the mark, then adopts a count of 0. */
  readonly seen: (queryClient: QueryClient, through: number) => Promise<void>;
  /** How long History keeps entries, in seconds, for the empty sentence. */
  readonly keptFor: UseSuspenseQueryOptions<number>;
  /** The list's own buttons beside its title; following one closes the list. */
  readonly actions?: (onFollow: () => void) => ReactNode;
};
