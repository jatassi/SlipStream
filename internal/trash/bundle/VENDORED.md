# Ported: TRaSH Guides

Source: https://github.com/TRaSH-Guides/Guides
Commit: 1a8f42d7ebc5e6e11a6fd0fb60470bb7bcf78906
License: MIT (`LICENSE` beside this file)

`snapshot.tar.gz` is TRaSH Guides' JSON at the commit above, in the layout of SlipStream's snapshot store: `commits/<commit>.json` maps each path `metadata.json` lists, and `metadata.json` and `LICENSE`, to its git blob sha, and `blobs/<sha>` holds each file verbatim. Every release embeds it.

`make arr-sync` writes this file. To change it, edit cmd/arr-sync/pins.json and run it again.
