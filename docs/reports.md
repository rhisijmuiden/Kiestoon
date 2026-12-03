# Reports

**Reports** (Reception menu, administrators only) puts the call figures of a period together in a PDF in your own
house style. Download it straight away, or let Kiestoon mail it every day, week or month.

![Reports](shot:reports)

## Put a report together

1. Click **New report** and give it a name, for example *Monthly management report*.
2. Choose the **Period**: today, yesterday, this week, last week, this month, last month or your own dates under
   **Custom**. With **Compare with the period before** every figure shows how much it went up or down.
3. Under **Which calls** you narrow the report down to some **numbers**, **queues** or **employees**. Leave them on
   *all* for the whole company.
4. Tick the **Sections** you want and drag them in the order you want them in the PDF.
5. Choose the **Report language** (English or Dutch) and click **Save**.

The **Preview** on the right is the real PDF and follows every change. **Download PDF** saves it, **CSV** gives the
same calls as a spreadsheet: one row per call with the direction, result, wait and talk time, who answered and
whether a missed caller was called back.

## Sections

| Section | What it shows |
| --- | --- |
| **Summary** | Total calls, answered, not answered, average wait and total talk time, with a short text and a donut of answered and not answered calls |
| **Calls per day** | A bar chart of answered and not answered calls per day (per hour for one day, per week or month for long periods) |
| **Busiest moments** | A heatmap per weekday and hour |
| **Inbound, outbound and internal** | The split per direction with the talk time |
| **Per incoming number** | How often each of your numbers was called, where it goes, and how many calls were answered |
| **Per employee** | Calls received, answered, missed, made, the average call and the total talk time |
| **Per queue and service level** | Offered, answered, service level, average wait, hung up and called back, per queue |
| **Missed calls** | The most recent 40 missed calls with the caller, the number called and whether the caller was called back (all of them are in the CSV) |
| **Call quality** | Average MOS and poor calls per trunk and the weakest phones (see [Call quality](call-quality.md)) |
| **On-call** | Per on-call team: who was on duty or backup and for how many hours, and the calls to the on-call number |

How Kiestoon counts:

- A call is everything that belongs to one conversation, also when it rang several phones or went through a queue.
- **Answered** means a person picked up (also a forward to a mobile number). A call that ended in voicemail counts as
  **not answered**; the summary says how many of those went to voicemail.
- A missed caller counts as **called back** when someone called that number afterwards, up to a day after the period.

## Layout

Under **Layout** you set the **Company name** and **Company logo** (PNG or JPEG, at most 512 KB) for every report. The
first page shows them in a dark header with the Kiestoon mark; every page has the date it was made, the page number
and *Powered by RHIS* at the bottom.

## Schedule a report

Click **Schedule** to have the open report mailed through your own [mail server](mail.md).

![Schedule a report](shot:report-schedule)

| How often | Sent | Covers |
| --- | --- | --- |
| **Daily** | every day (or only workdays) at the time you choose | that day up to the send time |
| **Weekly** | on the day and time you choose | the previous week, Monday to Sunday |
| **Monthly** | on the 1st at the time you choose | the previous month |

- **Recipients**: one or more e-mail addresses.
- **Subject**: `{period}` is replaced by the period, for example *Monthly report – November 2026*.
- **Attachments**: the PDF, and if you like the figures per call as CSV.
- **Do not send when there were no calls** skips empty reports, for example on a closed day.
- **Send to me now** mails the report to your own address (set it under [Users](users.md)).
- A report that cannot be delivered is not retried every minute: it waits for its next send moment. The
  [mail log](mail.md) shows what went wrong.

The list on the left shows when every report goes out. **Stop schedule** keeps the report but stops the mails.

Scheduled reports made on the wallboard settings page in earlier versions were moved here by themselves, with the
matching sections.
