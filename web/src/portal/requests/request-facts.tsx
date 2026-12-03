import type {
  RequestsLevelStage,
  RequestsLevelStageStage,
  RequestsMemberRequest,
  WorksContentType,
} from "../../api/gen/model";
import { countWords } from "../../format";
import { Fact, Facts } from "../../ui/facts";
import { List, ListRow } from "../../ui/list";
import { RelativeTime } from "../../ui/relative-time";
import { type Status, StatusMark } from "../../ui/status-mark";
import { Tray } from "../../ui/tray";

const people = { one: "person", many: "people" } as const;

const percent = ({ done, total }: { done: number; total: number }) =>
  total === 0 ? undefined : `${Math.floor((done / total) * 100)}%`;

const levelMarks: {
  readonly [S in RequestsLevelStageStage]: { status: Status; words: string };
} = {
  pending: { status: "wait", words: "Pending" },
  approved: { status: "run", words: "Searching" },
  searching: { status: "run", words: "Searching" },
  downloading: { status: "run", words: "Downloading" },
  processing: { status: "run", words: "Processing" },
  available: { status: "ok", words: "Ready to watch" },
  denied: { status: "bad", words: "Denied" },
};

function levelWords({ stage, progress }: RequestsLevelStage): string {
  const share = stage === "downloading" && progress !== null ? percent(progress) : undefined;
  return share === undefined ? levelMarks[stage].words : `${levelMarks[stage].words} ${share}`;
}

export function Levels({
  request,
  type,
}: {
  request: RequestsMemberRequest;
  type: WorksContentType;
}) {
  const [top] = type.levels;
  if (top === undefined || request.levels.length === 0) {
    return null;
  }
  return (
    <Tray title={top.many}>
      <List label={top.many}>
        {request.levels.map((level) => (
          <ListRow
            key={level.key}
            title={level.label}
            leading={<StatusMark status={levelMarks[level.stage].status} size={14} />}
            trailing={levelWords(level)}
          />
        ))}
      </List>
    </Tray>
  );
}

export function RequestFacts({
  request,
  type,
}: {
  request: RequestsMemberRequest;
  type: WorksContentType;
}) {
  return (
    <Facts look="sheet">
      <Fact label="Requested by">{request.requester ?? "Former Member"}</Fact>
      <Fact label="Requested on">
        <RelativeTime at={request.madeAt} form="clock" />
      </Fact>
      {request.decidedAt !== null && (
        <Fact label={request.stage === "denied" ? "Denied on" : "Approved on"}>
          <RelativeTime at={request.decidedAt} form="clock" />
        </Fact>
      )}
      {request.availableAt !== null && (
        <Fact label="Ready to watch on">
          <RelativeTime at={request.availableAt} form="clock" />
        </Fact>
      )}
      {type.items !== "one" && (
        <Fact label={`New ${type.item.many.toLowerCase()} as they air`}>
          {request.future ? "Yes" : "No"}
        </Fact>
      )}
      <Fact label="Followed by">
        {request.watchers === 0 ? "Nobody" : countWords(request.watchers, people)}
      </Fact>
      {request.note !== undefined && <Fact label="Note">{request.note}</Fact>}
    </Facts>
  );
}
