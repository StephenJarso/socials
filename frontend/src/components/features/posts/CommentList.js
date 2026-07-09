// src/components/features/posts/CommentList.js
'use client'

import { useState, useCallback, useMemo, useEffect, useRef } from 'react'
import Avatar from '@/components/ui/Avatar'
import { useAuth } from '@/hooks/useAuth'
import { getComments, createComment, addCommentReaction, removeCommentReaction } from '@/lib/apiClient'

const INITIAL_DISPLAY_COUNT = 3
const COMMENTS_PER_PAGE = 20

function CommentItem({ comment, postId, depth = 0, onReplyAdded, onReactionChange }) {
  const { user } = useAuth()
  const [showReplyForm, setShowReplyForm] = useState(false)
  const [replyText, setReplyText] = useState('')
  const [replySubmitting, setReplySubmitting] = useState(false)
  const [replyError, setReplyError] = useState('')
  const [optimisticReaction, setOptimisticReaction] = useState(comment.userReaction || null)
  const [reactionLoading, setReactionLoading] = useState(false)

  const formattedDate =
    comment.createdAt || comment.created_at
      ? new Date(comment.createdAt || comment.created_at).toLocaleDateString(undefined, {
          month: 'short',
          day: 'numeric',
          year: 'numeric',
        })
      : 'Just now'

  const handleReplyClick = () => {
    setShowReplyForm(!showReplyForm)
    if (depth > 0 && !replyText) {
      setReplyText(`@${comment.authorName} `)
    }
  }

  const handleReplySubmit = async (e) => {
    e.preventDefault()
    if (!replyText.trim()) return

    setReplySubmitting(true)
    setReplyError('')

    try {
      const parentId = depth > 0 ? comment.parent_id : comment.id
      const data = await createComment(postId, {
        content: replyText.trim(),
        parent_id: parentId,
      })

      setReplyText('')
      setShowReplyForm(false)

      if (onReplyAdded) {
        onReplyAdded(parentId, data)
      }
    } catch (err) {
      setReplyError(err?.response?.data?.message || 'Failed to post reply')
    } finally {
      setReplySubmitting(false)
    }
  }

  const handleReaction = async (reactionType) => {
    if (reactionLoading) return

    setReactionLoading(true)
    const previousReaction = optimisticReaction

    if (optimisticReaction === reactionType) {
      setOptimisticReaction(null)
    } else {
      setOptimisticReaction(reactionType)
    }

    try {
      if (optimisticReaction === reactionType) {
        await removeCommentReaction(comment.id)
      } else {
        await addCommentReaction(comment.id, reactionType)
      }

      if (onReactionChange) {
        onReactionChange(comment.id, optimisticReaction === reactionType ? null : reactionType)
      }
    } catch (err) {
      setOptimisticReaction(previousReaction)
    } finally {
      setReactionLoading(false)
    }
  }

  return (
    <div className="flex gap-3 mt-4 first:mt-0 relative group">
      <Avatar
        src={comment.authorAvatar}
        name={comment.authorName}
        alt={comment.authorName}
        fallback={comment.authorName?.[0]?.toUpperCase() || '?'}
        size={depth > 0 ? 'xs' : 'sm'}
      />
      <div className="min-w-0 flex-1">
        <div className="rounded-2xl bg-gray-50/80 p-3 hover:bg-gray-50 transition duration-150">
          <div className="flex items-center gap-2">
            <span className="text-sm font-semibold text-gray-900">{comment.authorName}</span>
            <span className="text-xs text-gray-400">•</span>
            <span className="text-xs text-gray-400">{formattedDate}</span>
          </div>
          <p className="mt-1 whitespace-pre-wrap text-sm text-gray-800">{comment.content}</p>

          {/* Comment Image */}
          {comment.imageUrl && (
            <div className="mt-2 rounded-xl overflow-hidden max-w-sm border border-gray-100 bg-white">
              <img
                src={comment.imageUrl}
                alt="Comment attachment"
                className="max-h-60 w-full object-cover"
              />
            </div>
          )}
        </div>

        {/* Action Buttons (Like / Reply) */}
        <div className="mt-1.5 flex items-center gap-3 pl-2">
          <button
            onClick={() => handleReaction('like')}
            disabled={reactionLoading}
            className={`flex items-center gap-1 text-xs font-medium transition duration-150 ${
              optimisticReaction === 'like'
                ? 'text-blue-600 font-bold'
                : 'text-gray-500 hover:text-blue-600'
            }`}
          >
            {optimisticReaction === 'like' ? 'Liked' : 'Like'}
            {comment.likesCount > 0 && <span className="ml-0.5 text-[10px] bg-blue-100 text-blue-700 px-1 rounded-full">{comment.likesCount}</span>}
          </button>

          <span className="text-gray-300 text-xs">•</span>

          <button
            onClick={handleReplyClick}
            className="flex items-center gap-1 text-xs font-medium text-gray-500 transition duration-150 hover:text-blue-600"
          >
            Reply
          </button>
        </div>

        {/* Reply Form */}
        {showReplyForm && (
          <div className="mt-3 pl-2 border-l-2 border-blue-500/20 ml-2">
            <form onSubmit={handleReplySubmit}>
              <div className="flex gap-2.5">
                <Avatar
                  src={user?.avatar_url}
                  name={[user?.first_name, user?.last_name].filter(Boolean).join(' ').trim() || user?.username || user?.nickname || 'You'}
                  size="xs"
                />
                <div className="flex-1">
                  <textarea
                    value={replyText}
                    onChange={(e) => setReplyText(e.target.value)}
                    placeholder="Write a reply..."
                    rows={2}
                    className="w-full resize-none rounded-xl border border-gray-200 bg-gray-50/50 p-2.5 text-sm text-gray-900 placeholder-gray-400 transition-all duration-150 focus:border-blue-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-blue-500/20"
                    disabled={replySubmitting}
                  />

                  {replyError && (
                    <div className="mt-2 rounded-lg border border-red-200 bg-red-50 p-2 text-xs text-red-600">
                      {replyError}
                    </div>
                  )}

                  <div className="mt-1.5 flex items-center justify-end gap-2">
                    <button
                      type="button"
                      onClick={() => {
                        setShowReplyForm(false)
                        setReplyText('')
                        setReplyError('')
                      }}
                      className="rounded-lg px-2.5 py-1 text-xs font-medium text-gray-600 transition hover:bg-gray-100"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      disabled={replySubmitting || !replyText.trim()}
                      className="rounded-lg bg-gradient-to-r from-blue-600 to-indigo-600 px-3 py-1 text-xs font-semibold text-white shadow-sm transition hover:shadow disabled:cursor-not-allowed disabled:opacity-50"
                    >
                      {replySubmitting ? 'Posting...' : 'Reply'}
                    </button>
                  </div>
                </div>
              </div>
            </form>
          </div>
        )}

        {/* Nested Replies with beautiful connector lines */}
        {comment.replies && comment.replies.length > 0 && (
          <div className="mt-3 pl-4 border-l border-gray-200 ml-3 space-y-4">
            {comment.replies.map((reply) => (
              <CommentItem
                key={reply.id}
                comment={reply}
                postId={postId}
                depth={depth + 1}
                onReplyAdded={onReplyAdded}
                onReactionChange={onReactionChange}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

// Build comment tree from flat list (parent comments at root, replies nested)
function buildCommentTree(comments) {
  const commentMap = new Map()
  const roots = []

  comments.forEach((comment) => {
    commentMap.set(comment.id, { ...comment, replies: [] })
  })

  comments.forEach((comment) => {
    const commentWithReplies = commentMap.get(comment.id)
    if (comment.parent_id) {
      const parent = commentMap.get(comment.parent_id)
      if (parent) {
        parent.replies.push(commentWithReplies)
      } else {
        roots.push(commentWithReplies)
      }
    } else {
      roots.push(commentWithReplies)
    }
  })

  return roots
}

function mergeComments(existingComments, newComments) {
  const existingIds = new Set(existingComments.map((c) => c.id))
  const uniqueNewComments = newComments.filter((c) => !existingIds.has(c.id))
  return [...existingComments, ...uniqueNewComments]
}

export default function CommentList({ comments: initialComments, postId, totalCount, onCommentAdded, onReactionChange, initiallyExpanded = false }) {
  const [allComments, setAllComments] = useState(() => initialComments || [])
  const [isExpanded, setIsExpanded] = useState(false)
  const [loadingMore, setLoadingMore] = useState(false)
  const [hasMoreComments, setHasMoreComments] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [expandAfterLoad, setExpandAfterLoad] = useState(false)
  const [allCommentsLoaded, setAllCommentsLoaded] = useState(false)
  
  const commentCountRef = useRef(allComments.length)
  commentCountRef.current = allComments.length

  const prevPostIdRef = useRef(postId)

  useEffect(() => {
    if (initiallyExpanded && allComments.length < (totalCount || allComments.length)) {
      const remainingCount = (totalCount || allComments.length) - allComments.length
      loadMoreComments(remainingCount)
    }
    if (initiallyExpanded) {
      setIsExpanded(true)
    }
  }, [initiallyExpanded])

  useEffect(() => {
    if (prevPostIdRef.current !== postId) {
      setAllComments(initialComments || [])
      setIsExpanded(false)
      setHasMoreComments(true)
      setLoadError('')
      prevPostIdRef.current = postId
    } else {
      setAllComments((prev) => {
        const newComments = (initialComments || []).filter((c) => !prev.some((pc) => pc.id === c.id))
        if (newComments.length > 0) {
          return mergeComments(prev, newComments)
        }
        return prev
      })
    }
  }, [initialComments, postId])

  useEffect(() => {
    if (expandAfterLoad && allComments.length >= effectiveTotalCount) {
      setIsExpanded(true)
      setExpandAfterLoad(false)
    }
  }, [expandAfterLoad, allComments.length, effectiveTotalCount])

  const effectiveTotalCount = totalCount != null ? totalCount : allComments.length
  const commentTree = useMemo(() => buildCommentTree(allComments), [allComments])

  const showViewMore = !isExpanded && (allComments.length < effectiveTotalCount || allCommentsLoaded)
  const showShowLess = isExpanded && effectiveTotalCount > INITIAL_DISPLAY_COUNT

  const handleReplyAdded = useCallback((parentId, newReply) => {
    setAllComments((prev) => {
      if (prev.some((c) => c.id === newReply.id)) return prev
      return [...prev, newReply]
    })

    if (onCommentAdded) {
      onCommentAdded(newReply)
    }
  }, [onCommentAdded])

  const loadMoreComments = useCallback(async (limit = COMMENTS_PER_PAGE) => {
    if (loadingMore || !hasMoreComments) return

    setLoadingMore(true)
    setLoadError('')

    try {
      const currentOffset = commentCountRef.current
      const newComments = await getComments(postId, { limit, offset: currentOffset })

      if (!newComments || newComments.length === 0) {
        setHasMoreComments(false)
        return
      }

      setAllComments((prev) => mergeComments(prev, newComments))

      if (newComments.length < limit) {
        setHasMoreComments(false)
      }
      
      setAllCommentsLoaded(true)
    } catch (err) {
      setLoadError(err?.response?.data?.message || 'Failed to load more comments')
    } finally {
      setLoadingMore(false)
    }
  }, [loadingMore, hasMoreComments, postId])

  const handleViewMore = async () => {
    if (allComments.length < effectiveTotalCount) {
      const remainingCount = effectiveTotalCount - allComments.length
      await loadMoreComments(remainingCount)
    }
    setIsExpanded(true)
    setAllCommentsLoaded(true)
  }

  const handleShowLess = () => {
    setIsExpanded(false)
  }

  const visibleComments = useMemo(() => {
    if (isExpanded) {
      return commentTree
    }
    return commentTree.slice(0, INITIAL_DISPLAY_COUNT)
  }, [isExpanded, commentTree])

  if (!commentTree || commentTree.length === 0) {
    return (
      <div className="py-4 text-center">
        <p className="text-sm text-gray-500">No comments yet. Be the first to comment!</p>
      </div>
    )
  }

  return (
    <div className="space-y-4">
      {visibleComments.map((comment) => (
        <CommentItem
          key={comment.id}
          comment={comment}
          postId={postId}
          depth={0}
          onReplyAdded={handleReplyAdded}
          onReactionChange={onReactionChange}
        />
      ))}

      <div className="text-center pt-2">
        {showViewMore && (
          <button
            onClick={handleViewMore}
            disabled={loadingMore}
            className="inline-flex items-center gap-2 rounded-lg px-3 py-1.5 text-xs font-semibold text-blue-600 transition-all duration-200 hover:bg-blue-50 hover:text-blue-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {loadingMore ? (
              <>
                <svg className="h-3.5 w-3.5 animate-spin" fill="none" viewBox="0 0 24 24">
                  <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                  <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
                </svg>
                Loading comments...
              </>
            ) : (
              'View More Comments'
            )}
          </button>
        )}

        {showShowLess && (
          <button
            onClick={handleShowLess}
            className="inline-flex items-center gap-2 rounded-lg px-3 py-1.5 text-xs font-semibold text-gray-600 transition-all duration-200 hover:bg-gray-100 hover:text-gray-700"
          >
            Show Less
          </button>
        )}

        {loadError && (
          <p className="mt-2 text-sm text-red-600">{loadError}</p>
        )}
      </div>
    </div>
  )
}
