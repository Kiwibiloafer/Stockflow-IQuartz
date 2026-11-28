interface ErrorBannerProps {
  message: string;
  detail?: string;
  onRetry?: () => void;
  onDismiss?: () => void;
}

export function ErrorBanner({ message, detail, onRetry, onDismiss }: ErrorBannerProps) {
  return (
    <div className="alert alert--error" role="alert">
      <div className="alert__content">
        <div className="alert__title">{message}</div>
        {detail && <div className="alert__detail">{detail}</div>}
      </div>
      <div className="alert__actions">
        {onRetry && (
          <button type="button" className="btn btn--secondary btn--sm" onClick={onRetry}>
            Retry
          </button>
        )}
        {onDismiss && (
          <button type="button" className="btn btn--ghost btn--sm" onClick={onDismiss}>
            Dismiss
          </button>
        )}
      </div>
    </div>
  );
}
