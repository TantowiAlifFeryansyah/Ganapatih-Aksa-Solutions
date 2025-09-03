import ShortenForm from '@/components/ShortenForm'
import StatsCard from '@/components/StatsCard'
import RedirectTokenCard from '@/components/RedirectTokenCard'

export default function Page() {
  return (
    <div className="grid gap-6">
      <ShortenForm />
      <StatsCard />
      <RedirectTokenCard />
    </div>
  )
}
