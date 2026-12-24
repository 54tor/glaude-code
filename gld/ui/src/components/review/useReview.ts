import { useCallback, useEffect, useState } from "react"
import {
  api,
  type Review,
  type ReviewComment,
  type ReviewFileDiff,
  type ReviewTarget,
} from "@/lib/api"
import { errMsg } from "@/lib/apiError"
import { toast } from "@/lib/notify"

export const commentKey = (comment: ReviewComment) =>
  `${comment.repo}\n${comment.path}\n${comment.side}\n${comment.line}`

export function useReview(
  dir: string,
  id: string,
  isOpen: boolean,
  canComment: boolean
) {
  const [target, setTarget] = useState<ReviewTarget>({})
  const [review, setReview] = useState<Review | null>(null)
  const [error, setError] = useState("")
  const [comments, setComments] = useState<ReviewComment[] | null>(null)
  const [openPath, setOpenPath] = useState("")
  const [fileDiff, setFileDiff] = useState<ReviewFileDiff | null>(null)

  useEffect(() => {
    if (!isOpen) return
    let isCurrent = true
    api.review(dir, id, target).then(
      (loadedReview) => {
        if (!isCurrent) return
        setReview(loadedReview)
        setError("")
      },
      (loadError) => isCurrent && setError(errMsg(loadError))
    )
    return () => {
      isCurrent = false
    }
  }, [dir, id, isOpen, target])

  useEffect(() => {
    if (!isOpen || !canComment) return
    let isCurrent = true
    api.reviewComments(dir, id).then(
      (response) => isCurrent && setComments(response.comments),
      (loadError) => isCurrent && setError(errMsg(loadError))
    )
    return () => {
      isCurrent = false
    }
  }, [dir, id, isOpen, canComment])

  const repo = review?.repo ?? ""
  const base = review?.base
  const commit = review?.commit ?? ""
  useEffect(() => {
    if (!isOpen || !repo || !base || !openPath) return
    let isCurrent = true
    api.reviewDiff(dir, id, { repo, base, commit }, openPath).then(
      (loadedDiff) => isCurrent && setFileDiff(loadedDiff),
      (loadError) => isCurrent && setError(errMsg(loadError))
    )
    return () => {
      isCurrent = false
    }
  }, [dir, id, isOpen, repo, base, commit, openPath])

  const openFile = useCallback((path: string) => {
    setError("")
    setFileDiff(null)
    setOpenPath(path)
  }, [])

  const changeTarget = useCallback(
    (nextTarget: ReviewTarget) => {
      openFile("")
      setTarget(nextTarget)
    },
    [openFile]
  )

  // La liste entière est réécrite : jamais à partir d'une liste qui n'a pas pu être lue.
  const changeComments = async (
    change: (existing: ReviewComment[]) => ReviewComment[]
  ) => {
    try {
      const existing = comments ?? (await api.reviewComments(dir, id)).comments
      const nextComments = change(existing)
      setComments(nextComments)
      await api.saveReviewComments(dir, id, nextComments)
    } catch (saveError) {
      toast.error(errMsg(saveError))
    }
  }

  const without = (existing: ReviewComment[], comment: ReviewComment) =>
    existing.filter(
      (candidate) => commentKey(candidate) !== commentKey(comment)
    )

  const putComment = (comment: ReviewComment) =>
    void changeComments((existing) => [...without(existing, comment), comment])

  const removeComment = (comment: ReviewComment) =>
    void changeComments((existing) => without(existing, comment))

  const clearComments = () =>
    api.clearReviewComments(dir, id).then(
      () => setComments([]),
      (clearError) => void toast.error(errMsg(clearError))
    )

  return {
    review,
    error,
    comments: comments ?? [],
    openPath,
    fileDiff,
    openFile,
    changeTarget,
    putComment,
    removeComment,
    clearComments,
  }
}
