import { Fragment, useCallback, useEffect, useState } from 'react';
import {
  api,
  ApiError,
  type ProgressReport,
  type Step,
  type Topic,
  type User,
} from './api';
import SimulatorMount from './components/SimulatorMount';
import TopicIcon, { CheckIcon } from './components/TopicIcon';
import deraahLogo from './assets/deraah-logo.webp';

export default function App() {
  const [user, setUser] = useState<User | null>(null);
  const [checkingSession, setCheckingSession] = useState(true);
  const [topics, setTopics] = useState<Topic[]>([]);
  const [selected, setSelected] = useState<{ topic: Topic; steps: Step[] } | null>(null);
  const [error, setError] = useState('');
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState<'all' | 'done' | 'todo'>('all');

  const loadTopics = useCallback(async () => {
    setTopics(await api.listTopics());
  }, []);

  useEffect(() => {
    api
      .me()
      .then(async (me) => {
        setUser(me);
        await loadTopics();
      })
      .catch(() => setUser(null))
      .finally(() => setCheckingSession(false));
  }, [loadTopics]);

  async function handleLogin(username: string, password: string) {
    const me = await api.login(username, password);
    setUser(me);
    await loadTopics();
  }

  async function handleLogout() {
    await api.logout();
    setUser(null);
    setTopics([]);
    setSelected(null);
  }

  async function openTopic(id: number) {
    setError('');
    try {
      setSelected(await api.getTopic(id));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'حدث خطأ');
    }
  }

  const reportProgress = useCallback(
    async (report: ProgressReport) => {
      if (!selected) return;
      const progress = await api.reportProgress(selected.topic.id, report);
      setSelected((cur) =>
        cur ? { ...cur, topic: { ...cur.topic, progress } } : cur,
      );
      setTopics((cur) =>
        cur.map((t) => (t.id === selected.topic.id ? { ...t, progress } : t)),
      );
    },
    [selected],
  );

  if (checkingSession) return <main className="centered">جارٍ التحميل…</main>;
  if (!user) return <LoginForm onLogin={handleLogin} />;

  let lastGroup = '';
  const visibleTopics = topics.filter((t) => {
    const done = !!t.progress?.completedPractice;
    if (filter === 'done' && !done) return false;
    if (filter === 'todo' && done) return false;
    if (query && !(t.title + t.description + t.group).includes(query)) return false;
    return true;
  });
  const doneCount = topics.filter((t) => t.progress?.completedPractice).length;

  return (
    <>
      <header>
        <img className="headLogo" src={deraahLogo} alt="درعه" />
        <div>
          <h1>{selected ? selected.topic.title : 'موضوعات السيستم'}</h1>
          <div className="sub">سيميليتور السيستم — أكاديمية درعه</div>
        </div>
        <div className="user-box">
          <span>
            {user.username} ({user.role === 'admin' ? 'مشرف' : 'متدرب'}) — أتممت{' '}
            {doneCount} من {topics.length}
          </span>
          <button type="button" onClick={() => void handleLogout()}>
            تسجيل الخروج
          </button>
        </div>
      </header>

      <div id="wrap">
        {error && <p className="error">{error}</p>}
        {selected ? (
          <SimulatorMount
            key={selected.topic.id}
            topic={selected.topic}
            steps={selected.steps}
            progress={selected.topic.progress}
            onReport={reportProgress}
            onBack={() => {
              setSelected(null);
              void loadTopics();
            }}
          />
        ) : (
          <div id="cardsView">
            <section className="hero">
              <div className="heroText">
                <div className="heroKicker">أكاديمية درعه — تدريب السيستم</div>
                <h2>تعلّم سيستم المعرض خطوة بخطوة</h2>
                <p>
                  كل موضوع: شرح تفاعلي بالماوس والصوت، ثم اختبار تطبيقي على نفس
                  الشاشات. أكمل الاختبار بنجاح لتظهر علامة الإتمام على الكارت.
                </p>
                <div className="heroStats">
                  <div className="stat">
                    <b>{topics.length}</b>
                    <span>موضوعًا</span>
                  </div>
                  <div className="stat">
                    <b>{doneCount}</b>
                    <span>مكتمل</span>
                  </div>
                  <div className="stat">
                    <b>{topics.length ? Math.round((doneCount / topics.length) * 100) : 0}%</b>
                    <span>نسبة الإنجاز</span>
                  </div>
                </div>
                <div className="heroBar">
                  <div
                    id="heroBarFill"
                    style={{
                      width: `${topics.length ? (doneCount / topics.length) * 100 : 0}%`,
                    }}
                  />
                </div>
              </div>
            </section>
            <div className="toolbar">
              <input
                id="cardSearch"
                type="search"
                placeholder="ابحث عن موضوع…"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
              />
              <div className="filters">
                {(
                  [
                    ['all', 'الكل'],
                    ['done', 'المكتمل'],
                    ['todo', 'غير المكتمل'],
                  ] as const
                ).map(([value, label]) => (
                  <button
                    key={value}
                    type="button"
                    className={`fbtn ${filter === value ? 'on' : ''}`}
                    onClick={() => setFilter(value)}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>
            <div className="cards">
              {visibleTopics.map((topic, i) => {
                const head =
                  topic.group && topic.group !== lastGroup ? topic.group : null;
                lastGroup = topic.group;
                const done = !!topic.progress?.completedPractice;
                return (
                  <Fragment key={topic.id}>
                    {head && <h3 className="grpHead">{head}</h3>}
                    <button
                      type="button"
                      className={`card ${done ? 'doneCard' : ''}`}
                      style={{ animationDelay: `${(i + 1) * 45}ms` }}
                      onClick={() => void openTopic(topic.id)}
                    >
                      <span className="check">
                        <CheckIcon />
                      </span>
                      <span className="iconTile">
                        <TopicIcon slug={topic.slug} />
                      </span>
                      <h3>{topic.title}</h3>
                    </button>
                  </Fragment>
                );
              })}
              {visibleTopics.length === 0 && (
                <p className="noRes">لا توجد موضوعات مطابقة لبحثك.</p>
              )}
            </div>
          </div>
        )}
      </div>
    </>
  );
}

function LoginForm({ onLogin }: { onLogin: (u: string, p: string) => Promise<void> }) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError('');
    try {
      await onLogin(username, password);
    } catch (err) {
      setError(
        err instanceof ApiError && err.status === 401
          ? 'اسم المستخدم أو كلمة المرور غير صحيحة'
          : 'تعذر تسجيل الدخول، حاول مرة أخرى',
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="centered">
      <form className="login-card" onSubmit={submit}>
        <img className="loginLogo" src={deraahLogo} alt="درعه" />
        <h1>سيميليتور السيستم — أكاديمية درعه</h1>
        <label>
          اسم المستخدم
          <input
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            autoComplete="username"
            required
          />
        </label>
        <label>
          كلمة المرور
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="current-password"
            required
          />
        </label>
        {error && <p className="error">{error}</p>}
        <button type="submit" disabled={busy}>
          {busy ? 'جارٍ الدخول…' : 'تسجيل الدخول'}
        </button>
      </form>
    </main>
  );
}
