interface Props { message: string; onRetry: () => void }

export function ErrorBanner({ message, onRetry }: Props) {
  return (
    <div className="rounded-md bg-red-50 border border-red-200 p-4 flex items-center justify-between">
      <p className="text-sm text-red-700">{message}</p>
      <button
        onClick={onRetry}
        className="ml-4 text-sm font-medium text-red-700 underline hover:no-underline"
      >
        Retry
      </button>
    </div>
  )
}
