import { join } from 'node:path'
import { expect, test } from '@playwright/test'
import { createShareLink, uploadFileAsDriveItem } from '../../drive/tests/helpers'
import { trackRealtimeClients } from '../../tinycld/tests/e2e/realtime-release'

const XLSX_MIME = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'

// An anonymous visitor on a viewer share link to a spreadsheet. The grid
// mounts the comments drawer for every visitor, and the drawer asked for a
// signed-in user before it checked whether it was open, so the page went to
// its error screen before the sheet showed.
//
// The workbook and the link are made through REST as the test user: the
// spec covers what the visitor sees, and making a spreadsheet and a link
// through the UI is covered by calc.spec.ts and drive's share specs.
test('an anonymous viewer sees a shared spreadsheet', async ({ browser }) => {
    const name = `anon-share-${Date.now()}.xlsx`
    const { id } = await uploadFileAsDriveItem({
        fixturePath: join(import.meta.dirname, 'assets', 'tiny.xlsx'),
        name,
        mimeType: XLSX_MIME,
    })
    const link = await createShareLink({ itemId: id, role: 'viewer' })

    const context = await browser.newContext()
    trackRealtimeClients(context)
    try {
        const page = await context.newPage()
        await page.goto(`/p/drive/share/${link.token}`)

        await expect(page.getByLabel('Cell A1', { exact: true })).toBeVisible()
        await expect(page.getByText('Authentication required')).toHaveCount(0)
    } finally {
        await context.close()
    }
})
