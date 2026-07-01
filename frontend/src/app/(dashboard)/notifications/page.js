'use client'

import React from 'react'
import NotificationItem from '@/components/features/notifications/NotificationItem'
import { useNotifications } from '@/context/NotificationContext'
import { acceptFollowRequest, declineFollowRequest } from '@/lib/apiClient'

export default function NotificationsPage() {
  const { notifications, markAsRead, refresh } = useNotifications()

  async function handleAccept(notification) {
    try {
      if (notification.type === 'follow_request') {
        await acceptFollowRequest(notification.from_user_id)
      }
      // Group invitations don't have a backend route yet (see
      // TODO_BACKEND_respondToGroupInvitation in lib/apiClient.js).
      await markAsRead(notification.id)
      await refresh()
    } catch (err) {
      console.error('Failed to accept notification action:', err)
    }
  }

  async function handleDecline(notification) {
    try {
      if (notification.type === 'follow_request') {
        await declineFollowRequest(notification.from_user_id)
      }
      await markAsRead(notification.id)
      await refresh()
    } catch (err) {
      console.error('Failed to decline notification action:', err)
    }
  }

  return (
    <div className="p-6">
      <h2 className="mb-4 text-lg font-semibold">Notifications</h2>
      <div className="rounded-lg bg-white shadow">
        {notifications.length === 0 && (
          <p className="p-6 text-center text-sm text-gray-500">No notifications yet.</p>
        )}
        {notifications.map((n) => (
          <NotificationItem
            key={n.id}
            notification={n}
            onAccept={handleAccept}
            onDecline={handleDecline}
          />
        ))}
      </div>
    </div>
  )
}