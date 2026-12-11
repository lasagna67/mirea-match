import { Brand } from '@/shared/ui/brand'

export function LoginHero() {
  return (
    <section className="relative flex min-h-52 flex-col overflow-hidden bg-brand-surface px-6 pt-6 pb-7 text-white md:min-h-full md:justify-center md:px-[8%] md:py-24">
      {/* Decorative orbits */}
      <svg
        viewBox="0 0 400 400"
        fill="none"
        aria-hidden="true"
        className="pointer-events-none absolute -top-20 -right-32 size-80 opacity-40 md:-top-24 md:-right-[40%] md:size-[min(75vw,900px)]"
      >
        <g stroke="currentColor" strokeWidth="0.8">
          <circle cx="200" cy="200" r="170" />
          <circle cx="200" cy="200" r="120" />

          <ellipse cx="200" cy="200" rx="195" ry="70" transform="rotate(-35 200 200)" />
        </g>

        <circle cx="125" cy="95" r="5" fill="currentColor" />
      </svg>

      {/* Brand */}
      <div className="relative flex items-center justify-between gap-3 md:absolute md:top-10 md:right-[8%] md:left-[8%] md:justify-start">
        <Brand variant="inverse" />

        <span className="text-[10px] font-extrabold tracking-widest text-cover-light md:border-l md:border-white/30 md:pl-3">
          РТУ МИРЭА
        </span>
      </div>

      {/* Heading */}
      <div className="relative mt-6 md:mt-0">
        <h1 className="max-w-[650px] text-[44px] leading-[1.05] font-extrabold tracking-tight md:text-[clamp(3rem,6vw,7rem)]">
          Найди своих
        </h1>

        <p className="mt-3 max-w-[420px] text-sm leading-relaxed font-medium text-cover-light md:mt-6 md:text-lg">
          Познакомься со студентами МИРЭА и договорись, где продолжить общение.
        </p>
      </div>
    </section>
  )
}
