import { TicketView } from "@/components/support/view/ticket-view"

export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params
  return <TicketView ticketId={id} />
}
