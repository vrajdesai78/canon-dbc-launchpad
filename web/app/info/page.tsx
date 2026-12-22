import { Walkthrough } from "./walkthrough"
import "./info.css"

export const metadata = { title: "How Canon works" }

export default async function Info({
  searchParams,
}: {
  searchParams: Promise<{ coin?: string }>
}) {
  return <Walkthrough initialCoin={(await searchParams).coin} />
}
