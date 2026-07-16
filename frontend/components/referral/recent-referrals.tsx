import { useTranslations } from "next-intl"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import type { ReferralEntry } from "@/services/referrals/referrals"

export function RecentReferrals({ items }: { items: ReferralEntry[] }) {
  const t = useTranslations("referral")
  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("recentReferrals")}</CardTitle>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t("colDate")}</TableHead>
              <TableHead>{t("colFriend")}</TableHead>
              <TableHead className="text-right">{t("colCredit")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {items.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={3}
                  className="text-muted-foreground text-center"
                >
                  {t("noReferrals")}
                </TableCell>
              </TableRow>
            ) : (
              items.map((r, i) => (
                <TableRow key={i}>
                  <TableCell>
                    {new Date(r.created_at).toLocaleDateString()}
                  </TableCell>
                  <TableCell className="font-mono">{r.friend}</TableCell>
                  <TableCell className="text-right">
                    {r.status === "rewarded" ? (
                      `+$${r.credit.toFixed(2)}`
                    ) : (
                      <Badge variant="secondary">{t("pending")}</Badge>
                    )}
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  )
}
