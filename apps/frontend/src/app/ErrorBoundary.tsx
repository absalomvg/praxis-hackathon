import { Component, type ErrorInfo, type ReactNode } from 'react';

interface ErrorBoundaryState {
  readonly hasError: boolean;
}

export class ErrorBoundary extends Component<{ readonly children: ReactNode }, ErrorBoundaryState> {
  override state: ErrorBoundaryState = { hasError: false };

  static getDerivedStateFromError(): ErrorBoundaryState {
    return { hasError: true };
  }

  override componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('Kobra.la UI error:', error, info.componentStack);
  }

  override render() {
    if (this.state.hasError) {
      return (
        <main>
          <div className="auth-loading" role="alert">
            <h1>Algo salió mal</h1>
            <p>Ocurrió un problema inesperado al mostrar esta pantalla.</p>
            <button
              type="button"
              className="auth-btn-primary"
              style={{ marginTop: '12px' }}
              onClick={() => window.location.reload()}
            >
              Recargar Kobra.la
            </button>
          </div>
        </main>
      );
    }
    return this.props.children;
  }
}
