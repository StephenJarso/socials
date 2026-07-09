'use client'

import React, { useState } from 'react'
import { useAuth } from '@/hooks/useAuth'
import { reactToMessage } from '@/lib/apiClient'

const REACTION_EMOJIS = ['👍', '❤️', '😂', '😮', '😢', '🙏']

export default function MessageBubble({ message }) {
  const { user } = useAuth()
  const currentUserId = user?.user_id || user?.id
  const [showPicker, setShowPicker] = useState(false)

  const isSelf =
    message.self ||
    (currentUserId &&
      (message.sender_id === currentUserId ||
        message.senderId === currentUserId ||
        message.from_user_id === currentUserId ||
        message.fromUserId === currentUserId))

  const isGroup = !!(message.group_id || message.groupId)

  const handleReactionClick = async (emoji) => {
    try {
      await reactToMessage(message.id, emoji, isGroup)
      setShowPicker(false)
    } catch (err) {
      console.error('Failed to react to message:', err)
    }
  }

  const reactions = message.reactions || []
  // Group reactions by emoji type
  const groupedReactions = reactions.reduce((acc, curr) => {
    acc[curr.reaction] = (acc[curr.reaction] || 0) + 1
    return acc
  }, {})

  return (
    <div className={`group flex items-start gap-2 ${isSelf ? 'flex-row-reverse' : 'flex-row'}`}>
      <div
        className={`relative max-w-[75%] rounded-2xl px-4 py-2.5 ${
          isSelf
            ? 'rounded-br-md bg-gradient-to-br from-blue-600 to-indigo-600 text-white shadow-sm shadow-blue-500/20'
            : 'rounded-bl-md border border-gray-100 bg-gray-50 text-gray-900'
        }`}
      >
        {!isSelf && message.sender_name && (
          <p className="text-xs font-bold text-blue-600 mb-1">{message.sender_name}</p>
        )}
        <p className="text-sm leading-relaxed">{message.text}</p>
        
        {/* Render reactions */}
        {reactions.length > 0 && (
          <div className="mt-2 flex flex-wrap gap-1">
            {Object.entries(groupedReactions).map(([emoji, count]) => {
              const hasReacted = reactions.some(
                (r) => r.user_id === currentUserId && r.reaction === emoji
              )
              return (
                <button
                  key={emoji}
                  type="button"
                  onClick={() => handleReactionClick(emoji)}
                  className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[10px] border transition-all ${
                    hasReacted
                      ? isSelf
                        ? 'bg-blue-500/30 border-blue-400 text-white'
                        : 'bg-blue-50 border-blue-200 text-blue-700'
                      : isSelf
                      ? 'bg-white/10 border-white/20 text-blue-100 hover:bg-white/20'
                      : 'bg-white border-gray-200 text-gray-600 hover:bg-gray-50'
                  }`}
                  title={reactions
                    .filter((r) => r.reaction === emoji)
                    .map((r) => r.username)
                    .join(', ')}
                >
                  <span>{emoji}</span>
                  {count > 1 && <span className="font-semibold">{count}</span>}
                </button>
              )
            })}
          </div>
        )}

        <p className={`mt-1.5 text-[10px] ${isSelf ? 'text-blue-200' : 'text-gray-400'}`}>
          {new Date(message.createdAt || Date.now()).toLocaleTimeString([], {
            hour: '2-digit',
            minute: '2-digit',
          })}
        </p>
      </div>

      {/* Hover action to add reaction */}
      <div className="relative flex items-center self-center opacity-0 group-hover:opacity-100 transition-opacity">
        <button
          type="button"
          onClick={() => setShowPicker(!showPicker)}
          className="p-1 rounded-full hover:bg-gray-100 text-gray-400 hover:text-gray-600 transition"
          title="React"
        >
          😀
        </button>
        {showPicker && (
          <div className={`absolute bottom-8 z-50 flex gap-1 rounded-full border border-gray-200 bg-white p-1.5 shadow-xl ${
            isSelf ? 'right-0' : 'left-0'
          }`}>
            {REACTION_EMOJIS.map((emoji) => (
              <button
                key={emoji}
                type="button"
                onClick={() => handleReactionClick(emoji)}
                className="h-7 w-7 text-sm hover:scale-125 transition flex items-center justify-center"
              >
                {emoji}
              </button>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
