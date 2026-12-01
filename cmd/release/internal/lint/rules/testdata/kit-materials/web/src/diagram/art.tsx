export const Part = () => <g data-role="storage" data-node-role="storage" />;
export const roleOf = (part: SVGElement) => part.dataset["role"];
export const nodeRoleOf = (part: SVGElement) => part.dataset["nodeRole"];
