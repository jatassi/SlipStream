import { useState } from "react";

import { sentenceOf } from "../../../../api/errors";
import type { NodesOpenCode } from "../../../../api/gen/model";
import { revokeJoinCode } from "../../../../api/gen/query/nodes/nodes";
import { Button } from "../../../../ui/button";
import { useClock } from "../../../../ui/clock";
import { List, ListRow } from "../../../../ui/list";
import type { PairingCodeView, PairingOpenCodes } from "../../../../ui/pairing";
import { Section } from "../../../../ui/section";
import { SignalLine } from "../../../../ui/signal-line";
// oxlint-disable-next-line import/max-dependencies -- each code row dates the code and revokes it
import { placeOf, timeForms, whenWords } from "../../../../ui/time-words";
import { useRefreshCodes } from "./codes";

/**
 * Every Join Code that may still pair a Node, so one handed out by mistake
 * can be revoked, with why the last revoke of each failed.
 */
export function useOpenCodes(codes: readonly NodesOpenCode[], current: string): PairingOpenCodes {
  const clock = useClock();
  const refreshCodes = useRefreshCodes();
  const [failures, setFailures] = useState<ReadonlyMap<string, string>>(new Map());
  const failed = (id: string, failure: string | undefined) => {
    setFailures((prev) => {
      const next = new Map(prev);
      if (failure === undefined) {
        next.delete(id);
      } else {
        next.set(id, failure);
      }
      return next;
    });
  };
  const clockOf = (at: string) => timeForms.clock(placeOf(at, clock));
  return {
    title: "Open Join Codes",
    revoke: "Revoke",
    codes: codes.map((code): PairingCodeView => {
      const made = `Made ${clockOf(code.createdAt)}`;
      const expires = `Expires ${clockOf(code.expiresAt)}`;
      const self = code.id === current;
      return {
        id: code.id,
        title: self ? "This code" : made,
        meta: self ? `${made} · ${expires}` : expires,
        revoke: self
          ? "Revoke this code"
          : `Revoke the code made ${whenWords(code.createdAt, "at", clock)}`,
        error: failures.get(code.id),
      };
    }),
    onRevoke: async (id) => {
      try {
        await revokeJoinCode(id);
        await refreshCodes();
        failed(id, undefined);
      } catch (error) {
        failed(id, sentenceOf(error));
      }
    },
  };
}

function RevokeButton({ code, open }: { code: PairingCodeView; open: PairingOpenCodes }) {
  const [revoking, setRevoking] = useState(false);
  return (
    <span className="flex items-center gap-2">
      {code.error !== undefined && (
        <SignalLine tone="fail" announce>
          {code.error}
        </SignalLine>
      )}
      <Button
        size="small"
        busy={revoking}
        aria-label={code.revoke}
        onClick={() => {
          setRevoking(true);
          void Promise.resolve(open.onRevoke(code.id)).finally(() => {
            setRevoking(false);
          });
        }}
      >
        {open.revoke}
      </Button>
    </span>
  );
}

/** The open codes where the dialog shows no pairing card: the code is loading, gone or made before a reload. */
export function OpenCodes({ open }: { open: PairingOpenCodes }) {
  if (open.codes.length === 0) {
    return null;
  }
  return (
    <Section title={open.title} count={open.codes.length}>
      <List label={open.title}>
        {open.codes.map((code) => (
          <ListRow
            key={code.id}
            title={code.title}
            meta={code.meta}
            trailing={<RevokeButton code={code} open={open} />}
          />
        ))}
      </List>
    </Section>
  );
}
