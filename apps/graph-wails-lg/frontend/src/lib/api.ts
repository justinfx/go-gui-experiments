// The Go side, through the generated Wails bindings (desktop IPC, or HTTP in
// server mode). Tests replace it with setApi().
import * as real from "../../bindings/gguix/apps/graph-wails-lg/graphservice.js";
import type * as models from "../../bindings/gguix/apps/graph-wails-lg/models.js";
import type * as gmodels from "../../bindings/gguix/core/graph/models.js";

export type { models, gmodels };
export type GNode = gmodels.Node;
export type GEdge = gmodels.Edge;
export type Palette = gmodels.Palette;
export type DetailView = models.DetailView;

export type Api = {
  AppInfo(): PromiseLike<models.AppInfo>;
  Palette(): PromiseLike<models.PaletteSet>;
  Layout(): PromiseLike<models.Layout>;
  Curve(): PromiseLike<models.Curve>;
  Statuses(): PromiseLike<string[]>;
  LoadPrefs(): PromiseLike<models.GraphPrefs>;
  SavePrefs(size: string, theme: string): PromiseLike<void>;
  Graph(size: string): PromiseLike<models.GraphView>;
  Detail(id: number): PromiseLike<models.DetailView>;
  Update(e: gmodels.Edit): PromiseLike<models.UpdateResult>;
  EmitMetric(event: string, fieldsJSON: string): PromiseLike<void>;
  Quit(): PromiseLike<void>;
};

let impl: Api = real as unknown as Api;
export function setApi(a: Api): void {
  impl = a;
}
export const api: Api = new Proxy({} as Api, {
  get: (_t, name: string) => (...args: unknown[]) => (impl as unknown as Record<string, (...a: unknown[]) => unknown>)[name](...args),
});
