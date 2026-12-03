# How Settings is grouped

Settings is the page an Admin opens to change how SlipStream works. Its sections sit in a few groups so an Admin can find one by what it is about. The groups, their order and the sections in each live in one table, `settingsGroups` in `web/src/settings/sections.tsx`, which draws both the desktop column and the phone list. `sections.test.ts` beside it holds each group to two to six sections and each id to one place.

## Group by the question the Admin is asking

An Admin comes to Settings with a question, such as "where do my files go?" or "why can't this person sign in?". Each group answers one kind of question, and its label names that kind in words the Admin already uses.

- Library: what do I collect, where does it live, and what is it called?
- Metadata and subtitles: which outside services describe and subtitle my library?
- Targets and Profiles: which versions of each Work do I want?
- Search and download: how does SlipStream find and fetch releases?
- Access: who can reach SlipStream, and how?
- System: how do the Nodes and the server itself run?

The first four groups follow the media pipeline in order. The last two are about running the server and come after, because an Admin visits them less often once setup is done.

## Place a new section

1. Ask which question above the section answers. Put it in that group.
2. Within the group, put the section an Admin needs first, or visits most, first. A section that another one reads from or links to comes after it.
3. If the section answers none of the questions, add a group only when at least two sections share the new question. One section on its own goes in the closest group until a second one joins it.
4. Keep the section's id stable. Its URL is `/settings/<id>`, and links across the app and in first-run setup point at it. The group is not part of the URL, so moving a section between groups breaks no link.

## Regroup when a group stops working

Regroup after a feature lands that adds sections, and at least once before each release candidate. A group needs attention when any of these is true:

- It would hold more than six sections. Split it by the two questions it now answers.
- Its label no longer describes every section in it. Rename it or move the odd section out.
- An Admin has to guess between two groups for one section. Merge the groups or sharpen their labels.

A group label is a short noun phrase. It never repeats a glossary term in a different sense. For example, "Quality" is a glossary term for one kind of release, so the Targets group is "Targets and Profiles", not "Quality". "Downloading" is a Role, so the download group is "Search and download".

## What stays out of Settings

A Settings section holds only settings that apply across the whole install. Everything narrower sits with the thing it belongs to:

- A Node's own settings, such as its port and log level, are sections on that Node's page, never a Settings section and never a new nav row.
- A setting the Controller stores for each Node, such as where that Node's Grabs go, sits on that Node's card in its feature's section.
- A setting of one Content Type sits under that type in Content Types. Naming is the one exception: each type's templates sit on its card in Naming, because an Admin compares them side by side.
- A setting of one record, such as an Indexer, a Download Client, a Target or a notification connection, sits on that record's sheet or editor.
- A value an Admin never tunes is a `Timings` entry, not a setting.

A setting can show in more than one place when an Admin would look for it there, such as a task's frequency on the Tasks page and in its feature's section. It still has one stored value.
