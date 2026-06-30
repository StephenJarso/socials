import React from 'react'
import { AuthProvider } from '@/context/AuthContext'
import { WebSocketProvider } from '@/context/WebSocketContext'
import { NotificationProvider } from '@/context/NotificationContext'
import './globals.css'

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>
        <AuthProvider>
          <WebSocketProvider>
            <NotificationProvider>{children}</NotificationProvider>
          </WebSocketProvider>
        </AuthProvider>
      </body>
    </html>
  )
}