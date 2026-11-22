<script lang="ts">
  // One graph node: title bar in Kind[kind], status dot, port rows.
  // Colors come from graph.Colors through app.palette.
  import { Handle, Position, type NodeProps } from "@xyflow/svelte";
  import { app, type NodeData } from "$lib/state.svelte";
  import { inHandle, outHandle, portY } from "$lib/geom";

  let { data }: NodeProps & { data: NodeData } = $props();
  const n = $derived(data.n);
  const p = $derived(app.palette!);
  const L = $derived(app.layout);
  const sel = $derived(!!data.sel);
  // Below 20% only the box and its title bar color are drawn (no text, ports or names).
  const full = $derived(app.lodLevel < 2);
</script>

<div
  class="gnode"
  data-node-id={n.id}
  style="width:{L.nodeWidth}px;height:{data.h}px;background:{p.NodeBody};border-color:{p.NodeBorder};color:{p.NodeText};{sel ? `outline:2px solid ${p.Selected};` : ''}"
>
  <div class="ghead" style="height:{L.nodeHeaderH}px;background:{p.Kind![n.kind]};color:{p.KindText}">
    {#if full}
      <span class="gtitle">{n.title}</span>
      <span class="gdot" style="background:{p.Status![n.status]}"></span>
    {/if}
  </div>
  {#each n.inputs as port, i (i)}
    {#if full}<span class="gport" style="left:{-L.portRadius}px;top:{portY(L, i) - L.portRadius}px;width:{2 * L.portRadius}px;height:{2 * L.portRadius}px;background:{p.Port![port.type]}"></span>
    <span class="gname gin" style="top:{portY(L, i)}px">{port.name}</span>{/if}
    <Handle type="target" position={Position.Left} id={inHandle(i)} isConnectable={false} class="ghandle" style="left:0;top:{portY(L, i)}px" />
  {/each}
  {#each n.outputs as port, i (i)}
    {#if full}<span class="gport" style="left:{L.nodeWidth - L.portRadius}px;top:{portY(L, i) - L.portRadius}px;width:{2 * L.portRadius}px;height:{2 * L.portRadius}px;background:{p.Port![port.type]}"></span>
    <span class="gname gout" style="top:{portY(L, i)}px">{port.name}</span>{/if}
    <Handle type="source" position={Position.Right} id={outHandle(i)} isConnectable={false} class="ghandle" style="left:{L.nodeWidth}px;top:{portY(L, i)}px" />
  {/each}
</div>

<style>
  .gnode {
    position: relative;
    box-sizing: border-box;
    border: 1px solid;
    border-radius: 6px;
    font: 12px/1 var(--font-sans, sans-serif);
  }
  .ghead {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 8px;
    border-radius: 5px 5px 0 0;
    font-weight: 600;
  }
  .gtitle {
    flex: 1;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .gdot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    flex: none;
  }
  .gport {
    position: absolute;
    border-radius: 50%;
  }
  .gname {
    position: absolute;
    transform: translateY(-50%);
    white-space: nowrap;
  }
  .gin {
    left: 10px;
  }
  .gout {
    right: 10px;
  }
  :global(.svelte-flow__handle.ghandle) {
    position: absolute;
    width: 0;
    height: 0;
    min-width: 0;
    min-height: 0;
    border: 0;
    background: transparent;
    transform: none;
    pointer-events: none;
  }
  /* Level of detail, set on the canvas by zoom (see geom.lod). */
  :global(.lod1) .gname,
  :global(.lod2) .gname,
  :global(.lod2) .gtitle,
  :global(.lod2) .gport {
    display: none;
  }
</style>
