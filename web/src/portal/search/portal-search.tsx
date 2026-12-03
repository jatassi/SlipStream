import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { Autocomplete } from "../../ui/autocomplete";
import { useMemberContext } from "../context";
import { usePortalMine } from "../mine";
import { useSettled } from "../settled";
import type { PortalSearchParams } from "./params";
import { SearchProblem } from "./results";
import { type Suggestion, readyQuery, requestableQuery, suggestionGroups } from "./suggestions";

const pause = 250;
const fewest = 2;

const noParams: PortalSearchParams = {};

/** The text in the field, which follows the address when Back changes it. */
function useFieldText(q: string) {
  const [text, setText] = useState(q);
  const [addressed, setAddressed] = useState(q);
  if (addressed !== q) {
    setAddressed(q);
    setText(q);
  }
  return [text, setText] as const;
}

/**
 * The suggestions for the text after a pause: Works ready to watch and
 * Works to request, read side by side. A newer keystroke moves both reads
 * to new keys, which aborts the older ones.
 */
function useSuggestions(text: string, type: string | undefined) {
  const ctx = useMemberContext();
  const { index } = usePortalMine();
  const typed = useSettled(text.trim(), pause);
  const asking = typed.length >= fewest && text.trim().length >= fewest;
  const ready = useQuery({
    ...readyQuery(typed, type, 4),
    enabled: asking,
    placeholderData: keepPreviousData,
  });
  const found = useQuery({
    ...requestableQuery(typed, type),
    enabled: asking && ctx.gate === "open",
    placeholderData: keepPreviousData,
  });
  const problem = found.isError ? <SearchProblem error={found.error} /> : null;
  return asking ? suggestionGroups(ready.data, found.data, problem, ctx, index) : [];
}

/** The search field, suggesting Works as the Member types. Enter with no row chosen shows the full results. */
export function PortalSearch({
  at,
  params = noParams,
  onPick,
}: {
  at: "bar" | "page";
  /** The search page's address, which the field shows and keeps. */
  params?: PortalSearchParams;
  /** What a picked suggestion opens in place of its Work's page. */
  onPick?: (picked: Suggestion) => void;
}) {
  const navigate = useNavigate();
  const [text, setText] = useFieldText(params.q ?? "");
  const groups = useSuggestions(text, params.type);
  return (
    <Autocomplete
      label="Search"
      placeholder="Search"
      value={text}
      onValueChange={setText}
      groups={groups}
      onPick={(picked) => {
        if (onPick !== undefined) {
          onPick(picked);
          return;
        }
        const { contentType, workKey } = picked;
        void navigate({
          to: "/portal/works/$contentType/$key",
          params: { contentType, key: workKey },
        });
      }}
      onSubmit={() => {
        const words = text.trim();
        void navigate({
          to: "/portal/search",
          search: { ...params, q: words === "" ? undefined : words },
        });
      }}
      fills={at === "page" ? "page" : "float"}
    />
  );
}
