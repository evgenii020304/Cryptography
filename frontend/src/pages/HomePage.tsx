import { Link } from 'react-router-dom'

const topics = [
  {
    path: '/rsa',
    num: 1,
    title: 'RSA',
    desc: 'Асимметричное шифрование на факторизации модуля n = p·q, атаки на слабые ключи',
  },
  {
    path: '/elgamal',
    num: 2,
    title: 'Эль-Гамаль',
    desc: 'Шифрование на задаче дискретного логарифма в группе Z_p*',
  },
  {
    path: '/ec',
    num: 3,
    title: 'Эллиптические кривые',
    desc: 'EC-ElGamal: арифметика точек и дискретное логарифмирование на кривой',
  },
  {
    path: '/polynomial',
    num: 4,
    title: 'Многочлены',
    desc: 'Учебная схема в кольце Z_q[x]/(x^n − 1), идеи решёточных конструкций',
  },
  {
    path: '/mersenne',
    num: 5,
    title: 'Числа Мерсена',
    desc: 'M_p = 2^p − 1 и тест Люка–Лемера на простоту',
  },
  {
    path: '/nminus1',
    num: 6,
    title: '(n−1)-методы',
    desc: 'Поллард p−1, тест Ферма и признак Поклингтона',
  },
]

export default function HomePage() {
  return (
    <div className="content">
      <div className="card">
        <h2>Математические основы криптологии</h2>
        <p>
          Интерактивное портфолио: генерация ключей, шифрование и разбор хода решения
          для классических криптосистем и теоретико-числовых методов. Backend — Go,
          интерфейс — React.
        </p>
      </div>

      <div className="topic-list">
        {topics.map((t) => (
          <Link key={t.path} to={t.path} className="topic-link">
            <div className="topic-num">{t.num}</div>
            <div className="topic-body">
              <div className="topic-title">{t.title}</div>
              <div className="topic-desc">{t.desc}</div>
            </div>
          </Link>
        ))}
      </div>
    </div>
  )
}
