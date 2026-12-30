export type Stock = {
  id:number; name:string; model:string; code:string; location_id:number; photo_id:number
  quantity:number|null; mode:'empty'|'presence'|'estimated'|'exact'
  category:string; tags:string; specs:string; notes:string; unit:string
}

export function snapshot(row:Stock) {
  return {mode:row.mode,quantity:row.quantity}
}

// One group per immutable item ID. The number of uncounted positions is
// separate so that even a mixed inventory never looks like an exact count.
export function groupStock(rows:Stock[]) {
  const groups = new Map<number,Stock[]>()
  for (const row of rows) {
    const group = groups.get(row.id)
    if (group) group.push(row)
    else groups.set(row.id,[row])
  }
  return groups
}

export function stockCount(rows:Stock[]) {
  let total = BigInt(0), unknown = 0, approximate = false
  for (const row of rows) {
    if (row.mode==='empty') continue
    if (row.quantity === null) unknown++
    else total += BigInt(row.quantity)
    if (row.mode === 'estimated') approximate = true
  }
  return {total,unknown,approximate}
}

export function summary(rows:Stock[]) {
  if (!rows.length || rows[0].mode === 'empty') return '已用完'
  const {total,unknown,approximate} = stockCount(rows)
  if (unknown === rows.length) return rows.length + ' 处有库存，数量未记'
  const count = (approximate ? '约 ' : '') + total + ' ' + rows[0].unit
  return unknown ? '已计 ' + count + '，另有 ' + unknown + ' 处未计数' : '合计 ' + count.trim()
}

export type PositionAction = 'edit'|'use'|'move'
export function positionCount(row:Stock) {
  if (row.quantity===null) return '有库存'
  return ((row.mode==='estimated'?'约 ':'')+row.quantity+' '+row.unit).trim()
}
