// src/components/features/posts/PostCard.js
'use client'

import React, { useState, useCallback } from 'react'
import Link from 'next/link'
import { getTokenFromCookie } from '@/lib/utils'
import Avatar from '@/components/ui/Avatar'
import { useAuth } from '@/hooks/useAuth'
import { createComment, uploadImage, deletePost, getCurrentUser } from '@/lib/apiClient'
import CommentList from '@/components/features/posts/CommentList'

export default function PostCard({ post, onReactionChange, onCommentAdded, commentPreview, currentUserId, onPostDeleted }) {
  const { user } = useAuth()
  const {
    authorName = 'Anonymous User',
    authorAvatar,
    createdAt,
    content = '',
    imageUrl,
    privacy = 'public',
    likesCount = 0,
    commentsCount = 0,
    id: postId,
    userReaction,
    author_id: authorId,
  } = post

  const [optimisticLikes, setOptimisticLikes] = useState(likesCount)
  const [optimisticReaction, setOptimisticReaction] = useState(userReaction || null)
  const [reactionLoading, setReactionLoading] = useState(false)
  const [showCommentForm, setShowCommentForm] = useState(false)
  const [commentText, setCommentText] = useState('')
  const [commentImage, setCommentImage] = useState(null)
  const [commentImagePreview, setCommentImagePreview] = useState('')
  const [commentSubmitting, setCommentSubmitting] = useState(false)
  const [commentError, setCommentError] = useState('')
  const [showAllComments, setShowAllComments] = useState(false)
  const [localCurrentUserId, setLocalCurrentUserId] = useState(null)
  const [deleting, setDeleting] = useState(false)
  const [shareSuccess, setShareSuccess] = useState(false)

  const handleShare = async () => {
    const shareUrl = `${window.location.origin}/post/${postId}`
    if (navigator.share) {
      try {
        await navigator.share({
          title: `Post by ${authorName}`,
          text: content,
          url: shareUrl,
        })
      } catch (err) {
        console.error('Error sharing:', err)
      }
    } else {
      try {
        await navigator.clipboard.writeText(shareUrl)
        setShareSuccess(true)
        setTimeout(() => setShareSuccess(false), 2000)
      } catch (err) {
        console.error('Error copying link:', err)
      }
    }
  }

  const effectiveCurrentUserId = currentUserId || localCurrentUserId

  React.useEffect(() => {
    if (currentUserId) return
    let cancelled = false
    getCurrentUser().then((data) => {
      if (!cancelled && data?.user_id) {
        setLocalCurrentUserId(data.user_id)
      }
    }).catch(() => {})
    return () => { cancelled = true }
  }, [currentUserId])

  const isOwner = effectiveCurrentUserId && authorId && effectiveCurrentUserId === authorId

  const handleDelete = async () => {
    if (deleting) return
    if (!window.confirm('Are you sure you want to delete this post?')) return

    setDeleting(true)
    try {
      await deletePost(postId)
      if (onPostDeleted) {
        onPostDeleted(postId)
      }
    } catch (err) {
      console.error('Failed to delete post:', err)
      setDeleting(false)
    }
  }

  const formattedDate = createdAt
    ? new Date(createdAt).toLocaleDateString(undefined, {
        month: 'short',
        day: 'numeric',
        year: 'numeric',
      })
    : 'Just now'

  const handleReaction = async (reactionType) => {
    if (reactionLoading) return

    setReactionLoading(true)
    const previousReaction = optimisticReaction
    const previousLikes = optimisticLikes

    if (optimisticReaction === reactionType) {
      setOptimisticReaction(null)
      setOptimisticLikes(optimisticLikes - 1)
    } else if (optimisticReaction) {
      setOptimisticReaction(reactionType)
      setOptimisticLikes(optimisticLikes + (reactionType === 'like' ? 1 : -1))
    } else {
      setOptimisticReaction(reactionType)
      setOptimisticLikes(optimisticLikes + 1)
    }

    try {
      const token = getTokenFromCookie()
      const method = optimisticReaction === reactionType ? 'DELETE' : 'POST'

      const response = await fetch(`/api/posts/${postId}/reactions`, {
        method,
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        credentials: 'include',
        body: JSON.stringify({ reaction_type: reactionType })
      })

      if (!response.ok) {
        throw new Error('Failed to update reaction')
      }

      if (onReactionChange) {
        onReactionChange(postId, optimisticReaction === reactionType ? null : reactionType)
      }
    } catch (err) {
      setOptimisticReaction(previousReaction)
      setOptimisticLikes(previousLikes)
    } finally {
      setReactionLoading(false)
    }
  }

  const handleCommentSubmit = async (e) => {
    e.preventDefault()
    if (!commentText.trim() && !commentImage) return

    setCommentSubmitting(true)
    setCommentError('')

    try {
      let imageUrl = null
      if (commentImage) {
        const uploadData = await uploadImage(commentImage)
        imageUrl = uploadData.image_url
      }

      const data = await createComment(postId, {
        content: commentText.trim(),
        image_url: imageUrl,
      })

      setCommentText('')
      setCommentImage(null)
      setCommentImagePreview('')
      setShowCommentForm(false)

      if (onCommentAdded) {
        onCommentAdded(postId, data)
      }
    } catch (err) {
      setCommentError(err?.response?.data?.message || 'Failed to post comment')
    } finally {
      setCommentSubmitting(false)
    }
  }

  const handleCommentImageChange = (e) => {
    const file = e.target.files[0]
    if (file) {
      setCommentImage(file)
      const reader = new FileReader()
      reader.onload = (event) => {
        setCommentImagePreview(event.target.result)
      }
      reader.readAsDataURL(file)
    }
  }

  const clearCommentImage = () => {
    setCommentImage(null)
    setCommentImagePreview('')
  }

  const handleCommentAdded = useCallback((newComment) => {
    if (onCommentAdded) {
      onCommentAdded(postId, newComment)
    }
  }, [onCommentAdded, postId])

  const privacyColors = {
    public: 'bg-green-100 text-green-700',
    friends: 'bg-blue-100 text-blue-700',
    private: 'bg-gray-100 text-gray-700',
  }

  return (
    <div className="group rounded-2xl border border-gray-100 bg-white shadow-sm transition-all duration-200 hover:shadow-md">
      {/* Header */}
      <div className="flex items-center justify-between p-4">
        <div className="flex items-center gap-3">
          <Avatar src={authorAvatar} name={authorName} alt={authorName} fallback={authorName[0]?.toUpperCase()} size="lg" />
          <div>
            <h4 className="text-sm font-semibold text-gray-900">{authorName}</h4>
            <div className="flex items-center gap-2 text-xs text-gray-500">
              <span>{formattedDate}</span>
              <span>•</span>
              <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${privacyColors[privacy] || privacyColors.public}`}>
                {privacy}
              </span>
            </div>
          </div>
        </div>
        <div className="flex items-center gap-1">
          {isOwner && (
            <button
              onClick={handleDelete}
              disabled={deleting}
              className="rounded-lg p-2 text-gray-400 opacity-0 transition-all group-hover:bg-red-50 group-hover:opacity-100 group-hover:text-red-600 disabled:cursor-not-allowed disabled:opacity-50"
              title="Delete post"
            >
              <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" d="M14.74 9l-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 013.478-.397m7.5 0v-.916c0-1.061-.94-1.75-1.816-1.618l-3.073.549a2.25 2.25 0 01-1.972-2.072l.549-3.073c.059-.877.635-1.623 1.707-1.623h.008" />
              </svg>
            </button>
          )}
          <button className="rounded-lg p-2 text-gray-400 opacity-0 transition-all group-hover:bg-gray-100 group-hover:opacity-100">
          <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" d="M12 6.75a.75.75 0 110-1.5.75.75 0 010 1.5zM12 12.75a.75.75 0 110-1.5.75.75 0 010 1.5zM12 18.75a.75.75 0 110-1.5.75.75 0 010 1.5z" />
          </svg>
        </button>
      </div>
    </div>

      {/* Content */}
      <div className="px-4 pb-3">
        <p className="whitespace-pre-wrap text-sm leading-relaxed text-gray-800">{content}</p>
      </div>

      {/* Image */}
      {imageUrl && (
        <div className="px-4 pb-3">
          <div className="overflow-hidden rounded-xl">
            <img
              src={imageUrl}
              alt="Post attachment"
              className="h-auto w-full object-cover transition-transform duration-300 group-hover:scale-[1.02]"
            />
          </div>
        </div>
      )}

      {/* Actions */}
      <div className="flex items-center justify-between border-t border-gray-100 px-4 py-2">
        <button
          onClick={() => handleReaction('like')}
          disabled={reactionLoading}
          className={`flex items-center gap-2 rounded-lg px-3 py-1.5 text-sm font-medium transition-all duration-200 ${
            optimisticReaction === 'like'
              ? 'bg-blue-50 text-blue-600'
              : 'text-gray-500 hover:bg-gray-100 hover:text-blue-600'
          }`}
        >
          <svg className="h-5 w-5" fill={optimisticReaction === 'like' ? 'currentColor' : 'none'} viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" d="M6.633 10.5c.806 0 1.533-.446 2.031-1.08a9.041 9.041 0 012.861-2.4c.723-.384 1.35-.956 1.653-1.715a4.498 4.498 0 00.322-1.672V3a.75.75 0 01.75-.75A2.25 2.25 0 0116.5 4.5c0 1.152-.26 2.243-.723 3.218-.266.558.107 1.282.725 1.282h3.126c1.026 0 1.945.694 2.054 1.715.045.422.068.85.068 1.285a11.95 11.95 0 01-2.649 7.521c-.388.482-.987.729-1.605.729H13.48c-.483 0-.964-.078-1.423-.23l-3.114-1.04a4.501 4.501 0 00-1.423-.23H5.904M14.25 9h2.25M5.904 18.75c.083.205.173.405.27.602.197.4-.078.898-.523.898h-.908c-.889 0-1.713-.518-1.972-1.368a12 12 0 01-.521-3.507c0-1.553.295-3.036.831-4.398C3.387 10.203 4.167 9.083 5.058 9.083h1.051c.491 0 .937.238 1.204.612.27.375.436.851.436 1.355 0 .085-.01.17-.029.252M12 15.75c-1.148 0-2.25-.47-3.06-1.3a4.501 4.501 0 00-1.08-1.08" />
          </svg>
          <span>{optimisticLikes}</span>
        </button>

        <button
          onClick={() => {
            const nextState = !showCommentForm
            setShowCommentForm(nextState)
            setShowAllComments(nextState)
          }}
          className={`flex items-center gap-2 rounded-lg px-3 py-1.5 text-sm font-medium transition-all duration-200 ${
            showCommentForm
              ? 'bg-blue-50 text-blue-600'
              : 'text-gray-500 hover:bg-gray-100 hover:text-blue-600'
          }`}
        >
          <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" d="M12 20.25c4.97 0 9-3.694 9-8.25s-4.03-8.25-9-8.25S3 7.444 3 12c0 2.104.859 4.023 2.273 5.48.432.447.74 1.04.586 1.641a4.483 4.483 0 01-.923 1.785A5.969 5.969 0 006 21c1.282 0 2.47-.402 3.445-1.087.81.22 1.668.337 2.555.337z" />
          </svg>
          <span>{commentsCount}</span>
        </button>

        <button
          onClick={handleShare}
          className={`flex items-center gap-2 rounded-lg px-3 py-1.5 text-sm font-medium transition-all duration-200 ${
            shareSuccess ? 'bg-green-50 text-green-600' : 'text-gray-500 hover:bg-gray-100 hover:text-blue-600'
          }`}
        >
          {shareSuccess ? (
            <>
              <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" d="M9 12.75L11.25 15 15 9.75M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span>Copied!</span>
            </>
          ) : (
            <>
              <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
                <path strokeLinecap="round" strokeLinejoin="round" d="M7.217 10.907a2.25 2.25 0 100 2.186m0-2.186c.18.324.283.696.283 1.093s-.103.77-.283 1.093m0-2.186l9.566-5.314m-9.566 7.5l9.566 5.314m0 0a2.25 2.25 0 103.935 2.186 2.25 2.25 0 00-3.935-2.186zm0-12.814a2.25 2.25 0 103.933-2.185 2.25 2.25 0 00-3.933 2.185z" />
              </svg>
              <span>Share</span>
            </>
          )}
        </button>
      </div>

      {/* Comments Section */}
      <div className="border-t border-gray-100">
        {/* Comment Preview (when not expanded) */}
        {!showAllComments && commentPreview && commentPreview.length > 0 && (
          <div className="px-4 py-3 space-y-3">
            {commentPreview.slice(0, 3).map((comment) => (
              <div key={comment.id} className="flex gap-3">
                <Avatar
                  src={comment.authorAvatar}
                  name={comment.authorName}
                  alt={comment.authorName}
                  fallback={comment.authorName?.[0]?.toUpperCase() || '?'}
                  size="sm"
                />
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-semibold text-gray-900">{comment.authorName}</span>
                    <span className="text-xs text-gray-400">•</span>
                    <span className="text-xs text-gray-400">
                      {new Date(comment.createdAt || comment.created_at).toLocaleDateString(undefined, {
                        month: 'short',
                        day: 'numeric',
                      })}
                    </span>
                  </div>
                  <p className="mt-1 text-sm text-gray-800 line-clamp-2">{comment.content}</p>
                  <div className="mt-1 flex items-center gap-3 text-xs text-gray-500">
                    {comment.likesCount > 0 && (
                      <span className="flex items-center gap-1">
                        <svg className="h-3 w-3" fill="currentColor" viewBox="0 0 24 24">
                          <path d="M6.633 10.5c.806 0 1.533-.446 2.031-1.08a9.041 9.041 0 012.861-2.4c.723-.384 1.35-.956 1.653-1.715a4.498 4.498 0 00.322-1.672V3a.75.75 0 01.75-.75A2.25 2.25 0 0116.5 4.5c0 1.152-.26 2.243-.723 3.218-.266.558.107 1.282.725 1.282h3.126c1.026 0 1.945.694 2.054 1.715.045.422.068.85.068 1.285a11.95 11.95 0 01-2.649 7.521c-.388.482-.987.729-1.605.729H13.48c-.483 0-.964-.078-1.423-.23l-3.114-1.04a4.501 4.501 0 00-1.423-.23H5.904M14.25 9h2.25M5.904 18.75c.083.205.173.405.27.602.197.4-.078.898-.523.898h-.908c-.889 0-1.713-.518-1.972-1.368a12 12 0 01-.521-3.507c0-1.553.295-3.036.831-4.398C3.387 10.203 4.167 9.083 5.058 9.083h1.051c.491 0 .937.238 1.204.612.27.375.436.851.436 1.355 0 .085-.01.17-.029.252M12 15.75c-1.148 0-2.25-.47-3.06-1.3a4.501 4.501 0 00-1.08-1.08" />
                        </svg>
                        {comment.likesCount > 0 && <span>{comment.likesCount}</span>}
                      </span>
                    )}
                    {comment.replies?.length > 0 && (
                      <span>{comment.replies.length} {comment.replies.length === 1 ? 'reply' : 'replies'}</span>
                    )}
                  </div>
                </div>
              </div>
            ))}
            {commentsCount > 3 && (
              <button
                onClick={() => setShowAllComments(true)}
                className="w-full text-left text-sm font-medium text-blue-600 hover:text-blue-700 py-2"
              >
                View More Comments
              </button>
            )}
          </div>
        )}

        {/* Expanded Comments List */}
        {showAllComments && (
          <div className="px-4 py-3">
            <CommentList
              comments={commentPreview}
              postId={postId}
              totalCount={commentsCount}
              onCommentAdded={handleCommentAdded}
              initiallyExpanded={true}
            />
          </div>
        )}
      </div>

      {/* Inline Comment Form */}
      {showCommentForm && (
        <div className="border-t border-gray-100 p-4">
          <form onSubmit={handleCommentSubmit}>
            <div className="flex gap-3">
              <Avatar
                src={user?.avatar_url}
                name={[user?.first_name, user?.last_name].filter(Boolean).join(' ').trim() || user?.username || user?.nickname || 'You'}
                size="md"
              />
              <div className="flex-1">
                <textarea
                  value={commentText}
                  onChange={(e) => setCommentText(e.target.value)}
                  placeholder="Write a comment..."
                  rows={3}
                  className="w-full resize-none rounded-xl border border-gray-200 bg-gray-50/50 p-3 text-sm text-gray-900 placeholder-gray-400 transition-all duration-200 focus:border-blue-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-blue-500/20"
                  disabled={commentSubmitting}
                />

                {/* Image preview */}
                {commentImagePreview && (
                  <div className="relative mt-3">
                    <img src={commentImagePreview} alt="Preview" className="max-h-48 rounded-xl object-cover" />
                    <button
                      type="button"
                      onClick={clearCommentImage}
                      className="absolute right-2 top-2 rounded-full bg-gray-900/60 p-1.5 text-white transition hover:bg-gray-900/80"
                    >
                      <svg className="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                      </svg>
                    </button>
                  </div>
                )}

                {commentError && (
                  <div className="mt-3 rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-600">
                    {commentError}
                  </div>
                )}

                <div className="mt-3 flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <label className="cursor-pointer rounded-lg p-2 text-gray-500 transition hover:bg-blue-50 hover:text-blue-600" title="Attach Image or GIF">
                      <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" d="M2.25 15.75l5.159-5.159a2.25 2.25 0 013.182 0l5.159 5.159m-1.5-1.5l1.409-1.409a2.25 2.25 0 013.182 0l2.909 2.909M3.75 21h16.5A2.25 2.25 0 0022.5 18.75V5.25A2.25 2.25 0 0020.25 3H3.75A2.25 2.25 0 001.5 5.25v13.5A2.25 2.25 0 003.75 21z" />
                      </svg>
                      <input
                        type="file"
                        accept="image/*,image/gif"
                        onChange={handleCommentImageChange}
                        className="hidden"
                        disabled={commentSubmitting}
                      />
                    </label>
                  </div>

                  <div className="flex items-center gap-2">
                    <button
                      type="button"
                      onClick={() => {
                        setShowCommentForm(false)
                        setCommentText('')
                        setCommentImage(null)
                        setCommentImagePreview('')
                        setCommentError('')
                      }}
                      className="rounded-xl px-4 py-2 text-sm font-medium text-gray-600 transition hover:bg-gray-100"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      disabled={commentSubmitting || (!commentText.trim() && !commentImage)}
                      className="rounded-xl bg-gradient-to-r from-blue-600 to-indigo-600 px-5 py-2 text-sm font-semibold text-white shadow-sm shadow-blue-500/30 transition-all duration-200 hover:shadow-md hover:shadow-blue-500/40 disabled:cursor-not-allowed disabled:opacity-50 active:scale-95"
                    >
                      {commentSubmitting ? (
                        <span className="flex items-center gap-2">
                          <svg className="h-4 w-4 animate-spin" fill="none" viewBox="0 0 24 24">
                            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                            <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
                          </svg>
                          Posting...
                        </span>
                      ) : (
                        'Comment'
                      )}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </form>
        </div>
      )}
    </div>
  )
}
