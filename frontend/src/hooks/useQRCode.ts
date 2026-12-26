import { useEffect, useState } from 'react'
import * as QRCode from 'qrcode'
import type { StudentResultSlip } from '@/utils/resultSlipUtils'

const qrCache = new Map<string, string>()

export function useQRCode(result: StudentResultSlip | null) {
  const [qr, setQR] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!result) {
      setQR(null)
      setError(null)
      return
    }

    const payload = {
      student: result.fullName,
      studentId: result.studentId,
      class: result._class,
      academicYear: result.academicYear,
      term: result.term,
      totalScore: result.totalScore,
      position: result.ranking,
      status: 'verified',
    }

    const cacheKey = JSON.stringify(payload)

    const cachedQR = qrCache.get(cacheKey)

    if (cachedQR) {
      setQR(cachedQR)
      setError(null)
      return
    }

    let cancelled = false

    const generateQR = async () => {
      try {
        setLoading(true)
        setError(null)

        const dataURL = await QRCode.toDataURL(
          JSON.stringify(payload),
          {
            width: 160,
            margin: 1,
            errorCorrectionLevel: 'M',
          }
        )

        if (cancelled) return

        qrCache.set(cacheKey, dataURL)
        setQR(dataURL)
      } catch (err) {
        if (!cancelled) {
          setQR(null)
          setError(
            err instanceof Error
              ? err.message
              : 'Failed to generate QR code.'
          )
        }
      } finally {
        if (!cancelled) {
          setLoading(false)
        }
      }
    }

    generateQR()

    return () => {
      cancelled = true
    }
  }, [result])

  return { qr, loading, error }
}
