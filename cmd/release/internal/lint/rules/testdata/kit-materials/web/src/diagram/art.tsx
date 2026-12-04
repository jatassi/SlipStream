export const Part = () => <g data-role="storage" data-node-role="storage" />;
export const roleOf = (part: SVGElement) => part.dataset["role"];
export const nodeRoleOf = (part: SVGElement) => part.dataset["nodeRole"];
export const Zoom = () => <div data-role="float" />;
export const Page = () => <main data-role="panel" />;
export const Bar = () => <nav data-role="m-tabbar" />;
