// UI-independent binding. Coordinates are integer pixel centres in a 1024×576 buffer.
export type Graph = {
  Nodes: { ID: string; Label: string; Kind: string; X: number; Y: number }[]
  Edges: { From: string; To: string; Type: string }[]
}
export async function createGraphEngine(bytes: ArrayBuffer) {
  const { instance } = await WebAssembly.instantiate(bytes)
  const memory = instance.exports.memory as WebAssembly.Memory
  const draw = instance.exports.draw as CallableFunction
  const pixels = 1024 * 576
  const start = memory.grow(48) * 65536
  const offset = start + pixels * 4
  const words = new Uint32Array(memory.buffer, offset)
  return function render(g: Graph): Uint8ClampedArray {
    if (g.Nodes.length > 10000 || g.Edges.length > 50000) throw RangeError("graph too large")
    const ids = new Map<string, number>()
    let k = 0
    for (const {ID,X,Y} of g.Nodes) {
      if (!Number.isInteger(X) || !Number.isInteger(Y) || X<3 || X>1020 || Y<3 || Y>572 || !ID || ids.has(ID))
        throw RangeError("invalid node")
      ids.set(ID, ids.size)
      words[k++] = X
      words[k++] = Y
    }
    for (const edge of g.Edges) {
      const s = ids.get(edge.From), t = ids.get(edge.To)
      if (s === undefined || t === undefined) throw RangeError("unknown endpoint")
      words[k++] = s
      words[k++] = t
    }
    draw(start, pixels, offset, k, ids.size, 0)
    return new Uint8ClampedArray(memory.buffer, start, pixels*4).slice()
  }
}
