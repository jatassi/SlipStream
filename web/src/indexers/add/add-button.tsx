import { Link } from "@tanstack/react-router";

import { Button } from "../../ui/button";

export function AddIndexerButton() {
  return (
    <Button nativeButton={false} icon="plus" render={<Link to="/settings/indexers/new" />}>
      Add Indexer
    </Button>
  );
}
