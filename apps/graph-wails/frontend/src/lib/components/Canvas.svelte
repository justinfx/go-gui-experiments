<script lang="ts">
  import { SvelteFlow, Background, BackgroundVariant, type Viewport } from "@xyflow/svelte";
  import "@xyflow/svelte/dist/base.css";
  import { app } from "$lib/state.svelte";
  import { lod } from "$lib/geom";
  import GraphNode from "./GraphNode.svelte";
  import GraphEdge from "./GraphEdge.svelte";
  import FlowBridge from "./FlowBridge.svelte";

  const nodeTypes = { g: GraphNode };
  const edgeTypes = { g: GraphEdge };
  let pane: HTMLDivElement;
  $effect(() => {
    app.pane = pane;
  });
  const p = $derived(app.palette!);
  const level = $derived(app.lodLevel);

  // Ctrl/Cmd+wheel (and trackpad pinch, which arrives as ctrl+wheel): about
  // 10% per mouse notch, proportionally less for small pinch deltas.
  function onwheel(e: WheelEvent) {
    if (!e.ctrlKey && !e.metaKey) return;
    e.preventDefault();
    e.stopPropagation();
    const r = pane.getBoundingClientRect();
    const d = Math.max(-1, Math.min(1, e.deltaY / 100));
    void app.zoomAt(e.clientX - r.left, e.clientY - r.top, app.viewport().zoom * Math.pow(1.1, -d));
  }
  $effect(() => {
    pane.addEventListener("wheel", onwheel, { capture: true, passive: false });
    return () => pane.removeEventListener("wheel", onwheel, { capture: true });
  });
</script>

<div bind:this={pane} class="relative h-full w-full lod{level}" style="background:{p.Canvas}" data-testid="canvas">
  <SvelteFlow
    bind:nodes={app.nodes}
    bind:edges={app.edges}
    {nodeTypes}
    {edgeTypes}
    minZoom={0.02}
    maxZoom={4}
    onlyRenderVisibleElements
    elementsSelectable={false}
    nodesConnectable={false}
    nodesFocusable={false}
    edgesFocusable={false}
    selectionOnDrag={false}
    selectionKey={null}
    multiSelectionKey={null}
    deleteKey={null}
    panOnScroll
    zoomOnScroll={false}
    zoomOnPinch
    zoomOnDoubleClick={false}
    zoomActivationKey={["Meta", "Control"]}
    disableKeyboardA11y
    proOptions={{ hideAttribution: true }}
    onmove={(_e: unknown, v: Viewport) => app.noteZoom(v.zoom)}
    onnodeclick={({ node }) => void app.select(Number(node.id))}
    onpaneclick={() => void app.select(null)}
    style="background:{p.Canvas}"
  >
    {#if app.zoom >= 0.3}
      <Background variant={BackgroundVariant.Dots} bgColor={p.Canvas} patternColor={p.Grid} gap={24} size={1.5} />
    {/if}
    <FlowBridge />
  </SvelteFlow>
  {#if app.loading}
    <div class="text-muted-foreground absolute inset-0 grid place-items-center text-sm">Loading…</div>
  {/if}
</div>
