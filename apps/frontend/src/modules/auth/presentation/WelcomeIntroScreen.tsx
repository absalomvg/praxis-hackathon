import { useEffect, useState } from 'react';

const INTRO_STORAGE_KEY = 'kobrala_intro_seen';
const SLIDE_DURATION_MS = 2800;

interface IntroSlide {
  readonly image: string;
  readonly tag: string;
  readonly titleLine1: string;
  readonly titleLine2: string;
  readonly subtitle: string;
}

const SLIDES: readonly IntroSlide[] = [
  {
    image: '/onboarding/welcome-abarrotes.jpg',
    tag: '0% COMISIÓN · CODI® BANXICO',
    titleLine1: 'Cobra en segundos.',
    titleLine2: 'Sin comisiones.',
    subtitle: 'Olvídate de terminales bancarias y rentas mensuales en tu negocio.',
  },
  {
    image: '/onboarding/welcome-carpintero.jpg',
    tag: 'EN PERSONA O A DISTANCIA',
    titleLine1: 'QR al instante o',
    titleLine2: 'directo al celular.',
    subtitle: 'Tu cliente escanea con su app bancaria o aprueba el cobro en segundos.',
  },
  {
    image: '/onboarding/welcome-instructor.jpg',
    tag: 'DIRECTO A TU BANCO',
    titleLine1: 'El dinero cae directo',
    titleLine2: 'a tu CUENTA.',
    subtitle: 'Sin intermediarios ni saldos retenidos. Disponible al momento.',
  },
];

export function hasSeenIntro(): boolean {
  try {
    return window.localStorage.getItem(INTRO_STORAGE_KEY) === '1';
  } catch {
    return false;
  }
}

export function markIntroSeen(): void {
  try {
    window.localStorage.setItem(INTRO_STORAGE_KEY, '1');
  } catch {
    /* Ignore storage errors in private browsing modes. */
  }
}

interface WelcomeIntroScreenProps {
  readonly onStart: () => void;
  readonly onGoToLogin: () => void;
}

export function WelcomeIntroScreen({ onStart, onGoToLogin }: WelcomeIntroScreenProps) {
  const [slideIndex, setSlideIndex] = useState(0);
  const [completed, setCompleted] = useState(false);

  useEffect(() => {
    if (completed) return;
    const timer = window.setTimeout(() => {
      if (slideIndex < SLIDES.length - 1) {
        setSlideIndex((prev) => prev + 1);
      } else {
        setCompleted(true);
      }
    }, SLIDE_DURATION_MS);
    return () => window.clearTimeout(timer);
  }, [slideIndex, completed]);

  function handleSelectSlide(index: number) {
    setSlideIndex(index);
  }

  function handleTapBody() {
    if (completed) return;
    if (slideIndex < SLIDES.length - 1) {
      setSlideIndex((prev) => prev + 1);
    } else {
      setCompleted(true);
    }
  }

  const current = SLIDES[slideIndex]!;

  return (
    <div className="flow-stage">
      <section className="flow-shell flow-welcome" aria-label="Bienvenida a Kobra.la">
        {SLIDES.map((slide, index) => (
          <div
            key={slide.image}
            className={`flow-welcome-bg${index === slideIndex ? ' is-visible' : ''}`}
            style={{ backgroundImage: `url('${slide.image}')` }}
            aria-hidden="true"
          />
        ))}
        <div className="flow-welcome-scrim" aria-hidden="true" />

        <div className="flow-welcome-top">
          <div className="flow-story-bars" role="group" aria-label="Progreso de introducción">
            {SLIDES.map((slide, index) => {
              const state =
                completed || index < slideIndex
                  ? 'is-done'
                  : index === slideIndex
                    ? 'is-active'
                    : '';
              return (
                <button
                  key={slide.tag}
                  type="button"
                  className={`flow-story-bar ${state}`}
                  aria-label={`Paso ${index + 1} de ${SLIDES.length}`}
                  onClick={() => handleSelectSlide(index)}
                >
                  <span key={`${index}-${slideIndex}-${completed ? '1' : '0'}`} className="flow-story-fill" />
                </button>
              );
            })}
          </div>

          <div className="flow-brand-lockup is-on-dark">
            <img
              src="/brand/logo-mark-light.png"
              alt=""
              className="flow-brand-mark"
              width={34}
              height={34}
              aria-hidden="true"
            />
            <span className="flow-brand-name">
              Kobra<span className="flow-brand-dot">.la</span>
            </span>
          </div>
        </div>

        <div
          className="flow-welcome-copy"
          role="button"
          tabIndex={0}
          aria-label="Toca para avanzar a la siguiente vista de bienvenida"
          onClick={handleTapBody}
          onKeyDown={(event) => {
            if (event.key === 'Enter' || event.key === ' ') {
              event.preventDefault();
              handleTapBody();
            }
          }}
        >
          <span className="flow-welcome-tag">{current.tag}</span>
          <h1>
            {current.titleLine1}
            <br />
            {current.titleLine2}
          </h1>
          <p>{current.subtitle}</p>
        </div>

        <div className="flow-welcome-footer">
          <button
            type="button"
            className={`flow-cta-accent${completed ? ' is-ready-pop' : ''}`}
            disabled={!completed}
            onClick={() => {
              markIntroSeen();
              onStart();
            }}
          >
            {completed ? 'Comenzar' : `Comenzar (${slideIndex + 1}/${SLIDES.length})`}
          </button>

          <button
            type="button"
            className="flow-cta-text-link"
            onClick={() => {
              markIntroSeen();
              onGoToLogin();
            }}
          >
            Ya tengo cuenta
          </button>
        </div>
      </section>
    </div>
  );
}
