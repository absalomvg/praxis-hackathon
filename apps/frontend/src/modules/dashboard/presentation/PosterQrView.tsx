import { useEffect, useId, useState, type ChangeEvent } from 'react';
import QRCode from 'qrcode';
import type { DashboardProfileDto, PosterQrResponse } from '@platform/contracts';
import { CONCEPT_MAX_LENGTH } from '../domain/dashboard';
import { ArrowLeftIcon, CodiQrGraphic, PrinterIcon, XIcon } from './DashboardIcons';

interface PosterQrViewProps {
  readonly profile: DashboardProfileDto;
  readonly clabeLabel: string;
  readonly onGeneratePosterQr: (concept?: string) => Promise<PosterQrResponse>;
  readonly onBack: () => void;
  readonly onOpenProfile: () => void;
}

export function PosterQrView({
  profile,
  clabeLabel,
  onGeneratePosterQr,
  onBack,
  onOpenProfile,
}: PosterQrViewProps) {
  const baseId = useId();
  const [step, setStep] = useState<'edit' | 'preview'>('edit');
  const [businessName, setBusinessName] = useState(
    (profile.business.name.trim() || profile.name.trim()).slice(0, CONCEPT_MAX_LENGTH),
  );
  const [logoDataUrl, setLogoDataUrl] = useState<string | null>(null);
  const [posterQr, setPosterQr] = useState<PosterQrResponse | null>(null);
  const [qrImageUrl, setQrImageUrl] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const bankReady = profile.business.bankReady;

  useEffect(() => {
    let active = true;
    async function renderQr() {
      if (!posterQr) {
        setQrImageUrl(null);
        return;
      }
      if (posterQr.qrImage) {
        setQrImageUrl(posterQr.qrImage);
        return;
      }
      try {
        const dataUrl = await QRCode.toDataURL(posterQr.qrString, {
          width: 560,
          margin: 2,
          color: { dark: '#0f172a', light: '#ffffff' },
        });
        if (active) setQrImageUrl(dataUrl);
      } catch {
        if (active) setQrImageUrl(null);
      }
    }
    void renderQr();
    return () => {
      active = false;
    };
  }, [posterQr]);

  function handleLogoChange(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    if (!file) return;
    if (file.size > 2 * 1024 * 1024) {
      setError('Elige una imagen de logo menor a 2 MB.');
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      setLogoDataUrl(typeof reader.result === 'string' ? reader.result : null);
      setError(null);
    };
    reader.readAsDataURL(file);
  }

  async function handleOpenPdfPreview() {
    if (loading) return;
    setError(null);

    if (!bankReady) {
      setStep('preview');
      return;
    }

    const desiredConcept = businessName.trim().slice(0, CONCEPT_MAX_LENGTH) || 'Pago en mostrador';
    if (posterQr && posterQr.concept === desiredConcept) {
      setStep('preview');
      return;
    }

    setLoading(true);
    try {
      const generated = await onGeneratePosterQr(desiredConcept);
      setPosterQr(generated);
      setStep('preview');
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : 'No pudimos generar tu QR fijo en este momento. Intenta de nuevo.',
      );
    } finally {
      setLoading(false);
    }
  }

  function handlePrint() {
    window.print();
  }

  const displayBusinessName = businessName.trim();

  return (
    <div className="v3-poster-wrap">
      {step === 'edit' ? (
        <div className="v3-poster-screen">
          <header className="v3-sub-topbar">
            <button type="button" className="v3-icon-btn" aria-label="Volver al inicio" onClick={onBack}>
              <ArrowLeftIcon />
            </button>
            <strong className="v3-sub-title">Imprimir cartel QR</strong>
            <span className="v3-topbar-spacer" />
          </header>

          <div className="v3-poster-body">
            <div className="v3-poster-intro">
              <strong>Cobra en tu mostrador o taller sin generar un QR cada vez</strong>
              <p>
                Imprime un cartel con tu <strong>QR fijo CoDi®</strong> para que tus clientes lo escaneen,
                capturen el <strong>monto que tú les indiques</strong> y paguen al instante sin comisiones. Solo
                espera la confirmación del cobro en tu cuenta.
              </p>
            </div>

            {!bankReady && (
              <button type="button" className="v3-status-banner" onClick={onOpenProfile}>
                <div>
                  <strong>Vista previa de diseño (CLABE en validación)</strong>
                  <span>
                    Cuando Banxico active tu {clabeLabel}, aquí se generará tu código QR real de Pey listo para
                    recibir pagos.
                  </span>
                </div>
                <span className="v3-chev" aria-hidden="true">
                  ›
                </span>
              </button>
            )}

            <div className="v3-field">
              <label htmlFor={`${baseId}-biz`}>Nombre del negocio (opcional)</label>
              <div className="v3-input-box">
                <input
                  id={`${baseId}-biz`}
                  type="text"
                  maxLength={CONCEPT_MAX_LENGTH}
                  placeholder="Ej. Abarrotes Don Pepe"
                  value={businessName}
                  onChange={(event) => setBusinessName(event.target.value)}
                />
              </div>
            </div>

            <div className="v3-field">
              <label htmlFor={`${baseId}-logo`}>Logo del negocio (opcional)</label>
              <div className="v3-upload-row">
                <label htmlFor={`${baseId}-logo`} className="v3-upload-btn">
                  <input
                    id={`${baseId}-logo`}
                    type="file"
                    accept="image/png,image/jpeg,image/webp,image/svg+xml"
                    hidden
                    onChange={handleLogoChange}
                  />
                  <span>{logoDataUrl ? 'Cambiar logo' : '⬆ Subir logo (PNG / JPG)'}</span>
                </label>
                {logoDataUrl && (
                  <button
                    type="button"
                    className="v3-text-link"
                    onClick={() => setLogoDataUrl(null)}
                  >
                    Quitar
                  </button>
                )}
              </div>
            </div>

            {error && (
              <p role="alert" className="db-error-banner">
                {error}
              </p>
            )}

            {/* Compact live preview (aligned with Kobra.la counter poster) */}
            <div className="v3-poster-card" aria-label="Vista previa rápida del cartel">
              <div className="v3-poster-brand-bar">
                <img
                  src="/brand/logo-mark-light.png"
                  alt=""
                  className="v3-poster-brand-mark"
                  width={28}
                  height={28}
                  aria-hidden="true"
                />
                <span className="v3-poster-brand-word">
                  Kobra<span>.la</span>
                </span>
              </div>

              <div className="v3-poster-inner">
                {logoDataUrl && <img src={logoDataUrl} alt="Logo del negocio" className="v3-poster-logo" />}
                {displayBusinessName && <h2 className="v3-poster-biz">{displayBusinessName}</h2>}
                <p className="v3-poster-headline">Paga aquí con CoDi®</p>

                <div className="v3-poster-qr-frame">
                  <span className="v3-qr-corner is-tl" aria-hidden="true" />
                  <span className="v3-qr-corner is-tr" aria-hidden="true" />
                  <span className="v3-qr-corner is-bl" aria-hidden="true" />
                  <span className="v3-qr-corner is-br" aria-hidden="true" />
                  {qrImageUrl ? (
                    <img src={qrImageUrl} alt="Código QR CoDi fijo del negocio" className="v3-poster-qr-img" />
                  ) : (
                    <CodiQrGraphic />
                  )}
                </div>

                <ol className="v3-poster-steps">
                  <li>
                    <span className="v3-poster-num">1</span>
                    <span>
                      <strong>Abre tu cámara y escanea el QR</strong>, o entra a tu app bancaria en{' '}
                      <strong>Pagar con QR CoDi®</strong>.
                    </span>
                  </li>
                  <li>
                    <span className="v3-poster-num">2</span>
                    <span>
                      Ingresa el <strong>monto que te indique el negocio</strong> y autoriza el pago.
                    </span>
                  </li>
                  <li>
                    <span className="v3-poster-num">3</span>
                    <span>
                      <strong>Espera la confirmación de pago</strong> en tu pantalla y muéstrala al negocio.
                    </span>
                  </li>
                </ol>

                <small className="v3-poster-foot">
                  Depósito directo vía CoDi® de Banxico · Kobra.la ({clabeLabel})
                </small>
              </div>
            </div>
          </div>

          <div className="v3-poster-footer">
            <button
              type="button"
              className="v3-cta-primary"
              disabled={loading}
              aria-busy={loading}
              onClick={() => void handleOpenPdfPreview()}
            >
              <PrinterIcon />
              <span>{loading ? 'Generando QR fijo en Pey…' : 'Generar PDF (Tamaño Carta)'}</span>
            </button>
          </div>
        </div>
      ) : (
        <div className="v3-poster-screen">
          <header className="v3-sub-topbar">
            <button
              type="button"
              className="v3-icon-btn"
              aria-label="Volver a editar cartel"
              onClick={() => setStep('edit')}
            >
              <ArrowLeftIcon />
            </button>
            <strong className="v3-sub-title">Vista previa PDF</strong>
            <button type="button" className="v3-icon-btn" aria-label="Cerrar" onClick={onBack}>
              <XIcon />
            </button>
          </header>

          <div className="v3-poster-body">
            <div className="v3-pdf-meta">
              <span>Hoja Tamaño Carta (8.5 × 11&quot;)</span>
              <span>{posterQr ? 'QR oficial CoDi® listo' : 'Vista previa de diseño'}</span>
            </div>

            <div className="v3-pdf-page" aria-label="Hoja tamaño carta lista para imprimir o guardar como PDF">
              <div className="v3-poster-brand-bar is-pdf">
                <img
                  src="/brand/logo-mark-light.png"
                  alt=""
                  className="v3-poster-brand-mark"
                  width={26}
                  height={26}
                  aria-hidden="true"
                />
                <span className="v3-poster-brand-word">
                  Kobra<span>.la</span>
                </span>
              </div>

              <div className="v3-pdf-inner">
                <div className="v3-pdf-head">
                  {logoDataUrl && <img src={logoDataUrl} alt="Logo del negocio" className="v3-poster-logo" />}
                  {displayBusinessName && <h2>{displayBusinessName}</h2>}
                  <p className="v3-poster-headline">Paga aquí con CoDi®</p>
                </div>

                <div className="v3-poster-qr-frame">
                  <span className="v3-qr-corner is-tl" aria-hidden="true" />
                  <span className="v3-qr-corner is-tr" aria-hidden="true" />
                  <span className="v3-qr-corner is-bl" aria-hidden="true" />
                  <span className="v3-qr-corner is-br" aria-hidden="true" />
                  {qrImageUrl ? (
                    <img src={qrImageUrl} alt="Código QR CoDi fijo para imprimir" className="v3-poster-qr-img" />
                  ) : (
                    <CodiQrGraphic />
                  )}
                </div>

                <ol className="v3-poster-steps">
                  <li>
                    <span className="v3-poster-num">1</span>
                    <span>
                      <strong>Abre tu cámara y escanea el QR</strong>, o entra a tu app bancaria en{' '}
                      <strong>Pagar con QR CoDi®</strong>.
                    </span>
                  </li>
                  <li>
                    <span className="v3-poster-num">2</span>
                    <span>
                      Ingresa el <strong>monto que te indique el negocio</strong> y autoriza el pago.
                    </span>
                  </li>
                  <li>
                    <span className="v3-poster-num">3</span>
                    <span>
                      <strong>Espera la confirmación de pago</strong> en tu pantalla y muéstrala al negocio.
                    </span>
                  </li>
                </ol>

                <small className="v3-poster-foot">
                  Depósito directo vía CoDi® de Banxico · Kobra.la ({clabeLabel})
                </small>
              </div>
            </div>
          </div>

          <div className="v3-poster-footer">
            <button
              type="button"
              className="v3-cta-primary"
              disabled={!bankReady || !posterQr}
              onClick={handlePrint}
            >
              <PrinterIcon />
              <span>
                {bankReady && posterQr
                  ? 'Descargar / Imprimir PDF'
                  : 'Activa tu CLABE en Perfil para imprimir QR oficial'}
              </span>
            </button>
            <button type="button" className="db-btn-secondary" onClick={() => setStep('edit')}>
              Editar cartel
            </button>
          </div>
        </div>
      )}

      {/* Dedicated US-Letter print layout (visible only in @media print) */}
      <div className="v3-print-sheet" aria-hidden="true">
        <div className="v3-print-brand-bar">
          <img src="/brand/logo-mark-light.png" alt="" className="v3-print-brand-mark" />
          <span className="v3-print-brand-word">
            Kobra<span>.la</span>
          </span>
        </div>

        <div className="v3-print-body">
          <div className="v3-print-head">
            {logoDataUrl && <img src={logoDataUrl} alt="" className="v3-print-logo" />}
            {displayBusinessName && <p className="v3-print-biz">{displayBusinessName}</p>}
            <h1>Paga aquí con CoDi®</h1>
          </div>

          <div className="v3-print-qr">
            <span className="v3-qr-corner is-tl" />
            <span className="v3-qr-corner is-tr" />
            <span className="v3-qr-corner is-bl" />
            <span className="v3-qr-corner is-br" />
            {qrImageUrl ? <img src={qrImageUrl} alt="" /> : <CodiQrGraphic />}
          </div>

          <div className="v3-print-instructions">
            <strong>¿Cómo pagar con CoDi® en segundos?</strong>
            <ol>
              <li>
                <strong>Abre tu cámara y escanea el QR</strong>, o entra a tu app bancaria en la opción{' '}
                <strong>Pagar con QR CoDi®</strong>.
              </li>
              <li>
                <strong>Ingresa el monto exacto</strong> que te indique el negocio y autoriza el pago.
              </li>
              <li>
                <strong>Espera la confirmación de pago exitoso</strong> en tu pantalla y muéstrala al negocio.
              </li>
            </ol>
          </div>

          <p className="v3-print-foot">
            Pago directo e inmediato a la cuenta del negocio vía CoDi® de Banxico · Generado con Kobra.la ({clabeLabel})
          </p>
        </div>
      </div>
    </div>
  );
}
