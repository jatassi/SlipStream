package certificates

import "github.com/jatassi/slipstream/internal/tasks"

const TaskID tasks.TaskID = "certificate-renewal"

// Task orders, renews or reads the certificate.
func (*Certificates) Task() tasks.Task { return tasks.Task{} }
