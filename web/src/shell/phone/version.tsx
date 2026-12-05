import { useQuery } from "@tanstack/react-query";

import { getGetUpdatesQueryKey, getUpdates } from "../../api/gen/query/updates/updates";

function versionWords(current: string | null | undefined): string {
  if (current === undefined) {
    return "SlipStream";
  }
  return current === null ? "Development build" : `SlipStream ${current}`;
}

export function Version() {
  const current = useQuery({
    queryKey: getGetUpdatesQueryKey(),
    queryFn: ({ signal }) => getUpdates({ signal }),
  }).data?.current;
  return <p className="py-1 text-center text-small text-muted">{versionWords(current)}</p>;
}
