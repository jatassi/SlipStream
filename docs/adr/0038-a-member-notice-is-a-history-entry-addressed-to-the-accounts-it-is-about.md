# A Member notice is a History entry addressed to the Accounts it is about

> Amended by [ADR NNNN](NNNN-a-subtitle-report-is-kept-by-subtitles-settles-in-the-write-that-places-fails-or-drops-its-subtitle-and-never-deletes-a-subtitle-file-slipstream-didnt-download.md).

This amends ADR 0020's stored derived facts, and builds on ADR 0026 and ADR 0027. A Member notice is a History entry that names its readers: the Accounts it is about, such as a Request's requester and the Accounts following it. The owner names them inside the Write that records the entry, and `notifications` sends the entry to each reader at least once and in order, through the same retry, pause and give-up rules the Admin's connections have. Decided in [S42 (Portal inbox and Member notifications)](https://github.com/jatassi/SlipStream/issues/167) and its build design.

- **Readers are named in the Write.** `requests` builds one notice per entry from one read of the Request, while every row the readers come from still exists. An Admin's delete removes the Request's followers in the same Write, and a pass-on changes the requester, so nothing could read the readers later. One table, `hears` in `internal/requests/notice.go`, maps each kind to its readers. A Member never hears their own action, and a pass-on's actor is SlipStream, so the new requester still hears that the Request is theirs. `entry.Row.RecordTo` takes the readers in an `entry.Address` beside the facts. `requests` calls it, and `subtitles` is the second caller, for a Subtitle report's Accounts ([ADR NNNN](NNNN-a-subtitle-report-is-kept-by-subtitles-settles-in-the-write-that-places-fails-or-drops-its-subtitle-and-never-deletes-a-subtitle-file-slipstream-didnt-download.md)).
- **Readers live beside the pending row, never in History.** `history.Captured` carries the Address to `notifications.Queue` in the same Write, and History stores none of it. Queue keeps the readers in `notifications_pending_reader`, which goes with the pending row at release, restore or replacement. The facts gain only the requester's Account id, so a render can tell "your Request" from someone else's.
- **Release fans out to every reader.** `targetsOf` stays the one pure filter, and now also answers a row in each reader's notifications list, a delivery to each of their connections that has the kind on, and the built-in Email it makes when a delivery to it would be written. A disabled reader still gets the list row, and nothing is sent or held for them.
- **Every Account has a built-in Email.** It is a Member connection to the Account's own address, over the Admin's mail server, with one switch per Member kind, made at release or by `editMyEmail` the first time it is needed. A Member's other connections send only to public addresses unless the Admin turns on "Let Member connections send to your local network".
- **Ready to watch waits, and a later one inside the wait replaces it.** A pending row with a fold key is due at its time plus "Wait before sending Ready to watch". A new entry with the same key takes the waiting row, readers and all, and is due at the later of the two due times. The key is the Request and its notice window, `request/{id}/{due in µs}`, so an overdue row that hasn't been released yet never loses a season to the next window.
- **Each picked level is stamped once.** `requests_level` holds, per level a Request picked whole, when its stage first read Available and the due time of the notice window it joined. Request partly ready to watch is recorded in the Write that sets the stamp, and its facts name exactly that window's levels. This is a fourth stored derived fact beside ADR 0020's three.
- **A pause ends when its cause does.** `lifts` in `internal/notifications/fresh.go` maps each pause reason a Member connection can't fix by editing to what ends it: the mail server saved, mail set up, the Account's address changed, or the local network allowed. The status read and the dispatcher's pass both read it, and one wake, `Freshened`, runs after each of those changes.

## Considered Options

- **Readers in the facts JSON.** Rejected. History keeps the facts for the entry's life, long after anyone needs the readers.
- **Readers worked out at release.** Rejected. A deleted Request's followers and a passed-on Request's old requester are gone by then.
- **A second outbox for Member notices, or the live hub.** Rejected. ADR 0026 rejected the hub for losing events on restart, and a second outbox would repeat the retry, pause and give-up rules.
- **A fold key naming only the Request.** Rejected. A waiting row that is overdue and not yet released would be replaced by the next season's entry, and that season's notice would drop the levels the first one named.
- **The ready email sent from memory after the Write**, as S41 (Member portal) did. Rejected. A crash or a refused send lost it, and nothing retried.

## Consequences

- A Member's switches are the `events` on their connection rows, as the Admin's are. A switch writes its kind and every kind that shares it, so Request partly ready to watch follows Ready to watch.
- A restore to a Backup taken before a stamp stamps the level again and records a second entry, as ADR 0020 says for `available_at`. Member connections are restored with the Backup like the Admin's.
- A History Clear or retention prune deletes each reader's list rows with their entry.
- Member connections stay out of the Admin's list, events, reach test and per-connection Health. One Health item, keyed `member-email`, reports Members' Emails stopped by the mail server.
- A later spec gives a kind Member words by adding a Member half to its catalog row and an entry in `hears`. Its kind reaches existing connections only through its own migration of their `events`.
