import { Link, useNavigate } from "@tanstack/react-router";

import type { WorksContentType } from "../../../api/gen/model";
import { Button, type ButtonLook } from "../../../ui/button";
import { Menu } from "../../../ui/menu";
import { addLabel } from "../../../works/fields";

export function AddMenu({ types }: { types: readonly WorksContentType[] }) {
  const navigate = useNavigate();
  return (
    <Menu
      label="Add a Work"
      trigger={
        <Button look="primary" icon="plus">
          Add
        </Button>
      }
      items={types.map((type) => ({
        label: addLabel(type),
        onSelect: () => {
          void navigate({ to: "/add", search: { contentType: type.id } });
        },
      }))}
    />
  );
}

export function AddButton({ type, look }: { type: WorksContentType; look: ButtonLook }) {
  return (
    <Button
      look={look}
      icon="plus"
      nativeButton={false}
      render={<Link to="/add" search={{ contentType: type.id }} />}
    >
      {addLabel(type)}
    </Button>
  );
}
