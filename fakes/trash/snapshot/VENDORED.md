# Ported: TRaSH Guides

Source: https://github.com/TRaSH-Guides/Guides
Commit: 1a8f42d7ebc5e6e11a6fd0fb60470bb7bcf78906
License: MIT (`LICENSE` beside this file)

`next.tar.gz` is fake-trash's snapshot B: TRaSH Guides' JSON at the commit above with `trashNextEdits` in `cmd/arr-sync/trashnext.go` applied, in the snapshot store's layout. It holds B's index and only the blobs the bundled snapshot A lacks.

`make arr-sync` writes this file. To change it, edit cmd/arr-sync/pins.json and run it again.
