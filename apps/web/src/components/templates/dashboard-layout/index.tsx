import type { ReactNode } from 'react'
import { DashboardShell } from '@/components/templates/dashboard-layout/dashboard-shell'
import { ShellOverlayProvider } from '@/components/templates/dashboard-layout/shell-overlay'

export function DashboardLayout({
  sectionsEnabled = false,
  sectionsTrigger,
}: {
  sectionsEnabled?: boolean
  sectionsTrigger?: ReactNode
}) {
  return (
    <ShellOverlayProvider sectionsEnabled={sectionsEnabled}>
      <DashboardShell sectionsTrigger={sectionsTrigger} />
    </ShellOverlayProvider>
  )
}
