import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { Progress, ProgressReport, Step, Topic } from '../api';
import { RENDERERS } from '../simulator/screens';

interface SimulatorMountProps {
  topic: Topic;
  steps: Step[];
  progress: Progress | null;
  onReport: (report: ProgressReport) => Promise<void>;
  onBack: () => void;
}

interface SimStep {
  guide: string;
  task: string;
  scr: string;
  act: string | null;
  type: string | null;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  state: any;
  audioUrl: string | null;
}

function toSimStep(step: Step): SimStep {
  const target = (step.target ?? {}) as Record<string, unknown>;
  return {
    guide: step.narrationText,
    task: step.instruction,
    scr: typeof target.scr === 'string' ? target.scr : 'home',
    act: typeof target.act === 'string' ? target.act : null,
    type: typeof target.type === 'string' ? target.type : null,
    state: target.state ?? {},
    audioUrl: step.audioFileId !== null ? `/api/files/${step.audioFileId}` : null,
  };
}

/**
 * محرك السيميليتور: شرح بماوس متحرك وصوت (ملف AI Studio إن وُجد، وإلا
 * صوت المتصفح مؤقتًا)، ثم اختبار على نفس الشاشات بتحقق مرن (أي قيمة
 * مكتوبة/مبلغ تعدي). التقدم يُحفظ عبر API: شاهد الشرح، محاولة عند بدء
 * الاختبار، خطأ عند كل ضغطة خاطئة، وإتمام عند النجاح.
 */
export default function SimulatorMount({ topic, steps, onReport, onBack }: SimulatorMountProps) {
  const simSteps = useMemo(() => steps.map(toSimStep), [steps]);
  const [mode, setModeState] = useState<'guide' | 'practice'>('guide');
  const [idx, setIdx] = useState(0);
  const [playing, setPlaying] = useState(false);
  const [captionError, setCaptionError] = useState(false);
  const [guideFinished, setGuideFinished] = useState(false);
  const [done, setDone] = useState<{ errors: number; secs: number } | null>(null);
  // شكل شاشات السيستم داخل الشرح: الأصلية (زي سيستم الشركة) افتراضيًا،
  // والمحسّنة الجلاسية اختيارية. اختيار المستخدم يتحفظ.
  const [originalTheme, setOriginalTheme] = useState<boolean>(() => {
    try {
      return localStorage.getItem('deraah-sim-theme') !== 'enhanced';
    } catch {
      return true;
    }
  });
  useEffect(() => {
    document.body.classList.toggle('sim-original', originalTheme);
    document.body.classList.toggle('sim-enhanced', !originalTheme);
    try {
      localStorage.setItem('deraah-sim-theme', originalTheme ? 'original' : 'enhanced');
    } catch {
      // ignore
    }
    return () => {
      document.body.classList.remove('sim-original', 'sim-enhanced');
    };
  }, [originalTheme]);

  const stageRef = useRef<HTMLDivElement>(null);
  const cursorRef = useRef<SVGSVGElement>(null);
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const playingRef = useRef(false);
  const errorsRef = useRef(0);
  const startRef = useRef<number | null>(null);
  const kpAmountRef = useRef('');
  const kpTimer = useRef<number | undefined>(undefined);
  const inputTimer = useRef<number | undefined>(undefined);
  const maxGuideIdx = useRef(0);
  const watchedReported = useRef(false);
  const idxRef = useRef(0);
  idxRef.current = idx;
  const modeRef = useRef(mode);
  modeRef.current = mode;

  const step = simSteps[idx];
  const screenHtml = useMemo(() => {
    if (!step) return '';
    const render = RENDERERS[step.scr as keyof typeof RENDERERS] ?? RENDERERS.home;
    return render(step.state ?? {});
  }, [step]);

  const report = useCallback(
    (r: ProgressReport) => {
      void onReport(r).catch(() => undefined);
    },
    [onReport],
  );

  const stopSpeak = useCallback(() => {
    if (audioRef.current) {
      audioRef.current.pause();
      audioRef.current = null;
    }
    if ('speechSynthesis' in window) window.speechSynthesis.cancel();
  }, []);

  const stopGuide = useCallback(() => {
    playingRef.current = false;
    setPlaying(false);
    stopSpeak();
  }, [stopSpeak]);

  useEffect(() => stopGuide, [stopGuide]);

  const reportWatched = useCallback(() => {
    if (watchedReported.current) return;
    watchedReported.current = true;
    report({ watchedDemo: true, lastStep: simSteps.length });
  }, [report, simSteps.length]);

  function setKp(v: string) {
    kpAmountRef.current = v;
    const el = stageRef.current?.querySelector('#kpVal');
    if (!el) return;
    const n = parseFloat(v || '0');
    el.textContent = Number.isNaN(n) ? '0.00' : n.toFixed(2);
  }

  // بعد رسم الشاشة: إبراز الهدف وتحريك الماوس ومحاكاة الكتابة في الشرح.
  useEffect(() => {
    kpAmountRef.current = '';
    setCaptionError(false);
    const stage = stageRef.current;
    const cursor = cursorRef.current;
    if (!stage || !step) return;
    if (mode === 'guide') {
      maxGuideIdx.current = Math.max(maxGuideIdx.current, idx);
      if (idx === simSteps.length - 1) reportWatched();
    }
    const raf = requestAnimationFrame(() => {
      if (mode !== 'guide') {
        if (cursor) cursor.style.display = 'none';
        return;
      }
      let el: HTMLElement | null = null;
      if (step.act === 'quiz') {
        el = stage.querySelector(`[data-act="quiz-${step.state?.correct}"]`);
      } else if (step.act === 'keypad') {
        el = stage.querySelector('[data-key="4"]');
      } else if (step.act) {
        const els = stage.querySelectorAll(
          `[data-act="${step.act}"], [data-input-act="${step.act}"]`,
        );
        el = (els[els.length - 1] as HTMLElement) ?? null;
      }
      if (el && el.tagName === 'INPUT' && step.type) {
        (el as HTMLInputElement).value = step.type;
      }
      if (step.act === 'keypad' && step.type) setKp(step.type);
      if (el?.classList.contains('tgl')) el.classList.add('on');
      if (el && cursor) {
        el.classList.add('hl');
        const r = el.getBoundingClientRect();
        const s = stage.getBoundingClientRect();
        cursor.style.display = 'block';
        cursor.style.left = `${((r.left - s.left + r.width / 2) / s.width) * 100}%`;
        cursor.style.top = `${((r.top - s.top + r.height / 2) / s.height) * 100}%`;
      } else if (cursor) {
        cursor.style.display = 'none';
      }
    });
    return () => cancelAnimationFrame(raf);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [mode, idx, screenHtml]);

  const speak = useCallback(
    (i: number) =>
      new Promise<void>((resolve) => {
        stopSpeak();
        const s = simSteps[i];
        if (!s) return resolve();
        if (s.audioUrl) {
          const audio = new Audio(s.audioUrl);
          audioRef.current = audio;
          audio.onended = () => resolve();
          audio.onerror = () => resolve();
          audio.play().catch(() => resolve());
        } else if ('speechSynthesis' in window) {
          const u = new SpeechSynthesisUtterance(s.guide);
          u.lang = 'ar-SA';
          u.rate = 0.95;
          u.onend = () => resolve();
          u.onerror = () => resolve();
          window.speechSynthesis.speak(u);
        } else {
          globalThis.setTimeout(resolve, 2600);
        }
      }),
    [simSteps, stopSpeak],
  );

  async function playGuide() {
    let i = idxRef.current >= simSteps.length - 1 ? 0 : idxRef.current;
    playingRef.current = true;
    setPlaying(true);
    setGuideFinished(false);
    while (playingRef.current) {
      setIdx(i);
      await speak(i);
      if (!playingRef.current) return;
      if (i < simSteps.length - 1) {
        i += 1;
        await new Promise((r) => window.setTimeout(r, 500));
      } else {
        break;
      }
    }
    playingRef.current = false;
    setPlaying(false);
    setGuideFinished(true);
    reportWatched();
  }

  function setMode(m: 'guide' | 'practice') {
    stopGuide();
    setModeState(m);
    setIdx(0);
    setDone(null);
    setGuideFinished(false);
    errorsRef.current = 0;
    if (m === 'practice') {
      startRef.current = Date.now();
      if (maxGuideIdx.current >= simSteps.length - 1) reportWatched();
      report({ attemptsDelta: 1, lastStep: 0 });
    } else {
      startRef.current = null;
    }
  }

  function advance() {
    const cur = idxRef.current;
    if (cur < simSteps.length - 1) {
      setIdx(cur + 1);
      if (cur + 1 === simSteps.length - 1 && modeRef.current === 'practice') {
        const secs = startRef.current
          ? Math.round((Date.now() - startRef.current) / 1000)
          : 0;
        setDone({ errors: errorsRef.current, secs });
        report({ completedPractice: true, lastStep: simSteps.length });
      }
    }
  }

  function wrong(el: HTMLElement | null) {
    errorsRef.current += 1;
    setCaptionError(true);
    report({ errorsDelta: 1, lastStep: idxRef.current });
    if (el) {
      el.classList.remove('shake');
      void el.offsetWidth;
      el.classList.add('shake');
    }
  }

  function handleStageClick(e: React.MouseEvent) {
    if (mode !== 'practice' || done) return;
    const target = e.target as HTMLElement;
    const current = simSteps[idxRef.current];
    const keyBtn = target.closest<HTMLElement>('[data-key]');
    if (keyBtn) {
      if (current.act !== 'keypad') {
        wrong(keyBtn);
        return;
      }
      const k = keyBtn.dataset.key ?? '';
      if (k === 'back') setKp(kpAmountRef.current.slice(0, -1));
      else if (k !== 'sign' && k !== 'abc')
        setKp((kpAmountRef.current + k).slice(0, 9));
      window.clearTimeout(kpTimer.current);
      if (parseFloat(kpAmountRef.current) > 0) {
        kpTimer.current = window.setTimeout(() => {
          if (simSteps[idxRef.current]?.act === 'keypad') advance();
        }, 1300);
      }
      return;
    }
    const el = target.closest<HTMLElement>('[data-act]');
    if (!el) return;
    const act = el.dataset.act;
    if (current.act === 'quiz') {
      if (act === `quiz-${current.state?.correct}`) advance();
      else wrong(el);
      return;
    }
    if (act !== current.act) {
      wrong(el);
      return;
    }
    if (el.classList.contains('tgl')) el.classList.toggle('on');
    const chk = el.querySelector('[data-chk]');
    if (chk) {
      chk.classList.add('on');
      chk.textContent = '✓';
    }
    advance();
  }

  function handleStageInput(e: React.FormEvent) {
    if (mode !== 'practice' || done) return;
    const input = e.target as HTMLInputElement;
    const act = input.dataset?.inputAct;
    if (!act) return;
    window.clearTimeout(inputTimer.current);
    if (simSteps[idxRef.current]?.act === act && input.value.trim()) {
      inputTimer.current = window.setTimeout(() => {
        if (simSteps[idxRef.current]?.act === act) advance();
      }, 900);
    }
  }

  if (!step) return <p>لا توجد خطوات لهذا الموضوع بعد.</p>;

  const caption =
    mode === 'guide' ? (
      <>
        {step.guide}
        {guideFinished && idx === simSteps.length - 1 && (
          <>
            <br />
            <b>جاهز؟ اضغط «ابدأ الاختبار» وطبّق بنفسك.</b>
          </>
        )}
      </>
    ) : done ? (
      'أتممت الموضوع بنجاح'
    ) : (
      <>
        {captionError && (
          <span className="err">مش دي الخطوة الصحيحة، جرّب تاني. </span>
        )}
        <b>نفّذ:</b> {step.task}
      </>
    );

  return (
    <>
      <div className="simHead">
        <button type="button" id="btnBack" onClick={onBack}>
          ➜ كل الموضوعات
        </button>
        <h2>{topic.title}</h2>
        <div className="modes themeSwitch" title="شكل شاشات السيستم داخل الشرح">
          <button
            type="button"
            className={originalTheme ? 'on' : ''}
            onClick={() => setOriginalTheme(true)}
          >
            النسخة الأصلية
          </button>
          <button
            type="button"
            className={!originalTheme ? 'on' : ''}
            onClick={() => setOriginalTheme(false)}
          >
            النسخة المحسّنة
          </button>
        </div>
        <div className="modes">
          <button
            type="button"
            className={mode === 'guide' ? 'on' : ''}
            onClick={() => setMode('guide')}
          >
            وضع الشرح
          </button>
          <button
            type="button"
            className={mode === 'practice' ? 'on' : ''}
            onClick={() => setMode('practice')}
          >
            الاختبار
          </button>
        </div>
      </div>

      <div id="stageBox">
        <div id="stage" ref={stageRef} onClick={handleStageClick} onInput={handleStageInput}>
          <div className="titlebar">
            <span>Store Commerce</span>
            <span className="win">— ▢ ✕</span>
          </div>
          <div
            id="screenRoot"
            key={`${mode}-${idx}`}
            dangerouslySetInnerHTML={{ __html: screenHtml }}
          />
          <svg id="cursor" ref={cursorRef} viewBox="0 0 24 24" style={{ display: 'none' }}>
            <path d="M4 2 L20 12 L12 13.5 L9 21 Z" fill="#fff" stroke="#222" strokeWidth="1.6" />
          </svg>
          {done && (
            <div id="done" style={{ display: 'flex' }}>
              <h2>أحسنت</h2>
              <p>
                أتممت موضوع «{topic.title}» بنفسك — أخطاء: {done.errors} — الوقت:{' '}
                {done.secs} ثانية
              </p>
              <button type="button" onClick={onBack}>
                رجوع للكروت
              </button>
              <button
                type="button"
                style={{ background: 'rgba(255,255,255,.15)' }}
                onClick={() => setMode('practice')}
              >
                إعادة الاختبار
              </button>
            </div>
          )}
        </div>
      </div>

      <div id="prog">
        <div
          id="progBar"
          style={{
            width: `${simSteps.length > 1 ? (idx / (simSteps.length - 1)) * 100 : 100}%`,
          }}
        />
      </div>

      <div id="caption">
        <div id="capText">{caption}</div>
        {mode === 'guide' && (
          <div className="ctl">
            <button
              type="button"
              disabled={idx === 0}
              onClick={() => {
                stopGuide();
                if (idx > 0) setIdx(idx - 1);
              }}
            >
              السابق
            </button>
            <button type="button" onClick={() => (playing ? stopGuide() : void playGuide())}>
              {playing ? '⏸ إيقاف' : '▶ تشغيل الشرح'}
            </button>
            <button
              type="button"
              onClick={() => {
                stopGuide();
                if (idx < simSteps.length - 1) setIdx(idx + 1);
                else setMode('practice');
              }}
            >
              {idx === simSteps.length - 1 ? 'ابدأ الاختبار ➜' : 'التالي'}
            </button>
          </div>
        )}
      </div>
    </>
  );
}
