import { Link } from "@tanstack/react-router";

export function TaskLink() {
  return (
    <Link
      to="/tasks/$taskId"
      params={{ taskId: "backup" }}
      className="underline decoration-muted underline-offset-4 hover:decoration-text"
    >
      Open the Backup task
    </Link>
  );
}
