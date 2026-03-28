# Fix Print Detection — Design Spec

## Problem

Receipts don't print when a sale is completed in the Wails desktop wrapper.

**Root cause:** `isDesktopApp()` in `printService.ts` checks for `matsware_server_url` in `localStorage`. The Wails embedded frontend sets this key on its own origin (e.g. `wails://localhost`), then navigates via `window.location.href` to the admin server (e.g. `http://192.168.x.x`). Because `localStorage` is origin-scoped, the key is not accessible on the admin server's origin. `isDesktopApp()` returns `false`, and the print HTTP call is skipped.

## Solution

Replace `isDesktopApp()` with `isPrintServerAvailable()` as the gate for printing. This function already exists — it pings `GET http://127.0.0.1:41235/status` and returns `true` if the local Go print server responds.

This is correct because the print server only runs inside the desktop wrapper. If it's reachable, printing should happen. No localStorage, no origin issues.

## Files to change

All changes are in `../matsware_pos_frontend/`:

### 1. `src/hooks/usePos.ts` (lines 100-114)

Replace the `isDesktopApp()` import and check with `isPrintServerAvailable()`:

```typescript
// Auto-print receipt when the local print server is running.
import('@/lib/pos/printService').then(async ({ isPrintServerAvailable, printReceipt }) => {
  if (!await isPrintServerAvailable()) return
  try {
    const receiptData = await posApi.getReceipt(response.saleId)
    const result = await printReceipt(receiptData)
    if (!result.success) {
      toast.warning('Receipt printing failed', { description: result.message })
    }
  } catch (err) {
    console.warn('[Print] Failed to print receipt:', err)
  }
}).catch(() => {})
```

### 2. `src/routes/sales.tsx` (lines 67-79)

Replace `isDesktopApp()` with `isPrintServerAvailable()` in the reprint handler:

```typescript
const handleReprintReceipt = async (saleId: string) => {
  try {
    const { isPrintServerAvailable, printReceipt } = await import('@/lib/pos/printService')
    if (await isPrintServerAvailable()) {
      const receiptData = await posApi.getReceipt(saleId)
      const result = await printReceipt(receiptData)
      if (result.success) {
        toast.success('Receipt sent to printer')
      } else {
        toast.error('Print failed', { description: result.message })
      }
      return
    }
    // Fallback: download as file when print server is not available.
    // ... existing download logic ...
  } catch (error) {
    toast.error('Failed to download receipt')
  }
}
```

### 3. `src/lib/pos/printService.ts` (optional cleanup)

`isDesktopApp()` can be removed since nothing will use it after the above changes. No other files reference it.

## What stays the same

- `printServer.go` — no changes
- `receipt.go` — no changes
- `print_linux.go` / `print_windows.go` — no changes
- `app.go` — no changes
- `main.js` (Wails frontend) — no changes

## Verification

1. Run the desktop app with USB thermal printer connected
2. Complete a POS sale — receipt should auto-print
3. Go to Sales page, click reprint on a completed sale — receipt should print
4. Open the admin URL in a regular browser (no desktop wrapper) — reprint should fall back to file download
5. Check browser console for `[Print]` log messages if debugging needed
