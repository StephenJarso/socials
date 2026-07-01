import React from 'react'
import ProtectedRoute from '@/context/ProtectedRoute'
import Navbar from '@/components/layout/Navbar'
import Sidebar from '@/components/layout/Sidebar'

export default function DashboardLayout({ children }) {
  return (
    <ProtectedRoute>
      <Navbar />
      <div className="app-grid container">
        <aside className="sidebar">
          <Sidebar />
        </aside>
        <main>{children}</main>
        <div>{/* right column: placeholders for trends/ads */}</div>
      </div>
    </ProtectedRoute>
  )
}