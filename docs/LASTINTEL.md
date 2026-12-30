# lastintel.io

The app can read alliances from lastintel.io through its MCP tools. Showing that data in another
product needs lastintel's written permission (section 7 of its terms), so the source is off until
the operator sets `LASTINTEL`. Each operator needs a permission of their own.

The conditions the code keeps to:

- **MCP tools only**, never the site's own JSON, with an API token kept on the server
  (`LASTINTEL_TOKEN`). `LASTINTEL=on` without a token counts as `admins`.
- **Source and fetch time wherever figures appear**: the line at the bottom of each page
  that can show them (`lastIntelPages`; add a page there when it starts to), and per alliance in External Alliances (`external_alliances.lastintel_at`).
- **History only for our own members.** Another alliance keeps its latest copy: no history table,
  and no prefill of a VS League week, takes its figures. The registry refresh and the Scout Report
  overwrite the row, and the report's members are never stored (`lastintel_alliances.go`). The NAP
  tab's server ranking lives in memory only (`lastintel_nap.go`).
- **No export or re-serving**: `lastintel_fields` blanks them in the Members export, and tables
  marked `data-lastintel-figures` have none. A new export or outside API must leave them out.
- **No commander portraits.**
- For logged-in members of one alliance, non-commercial. lastintel agreed to a voluntary tip jar
  (`TIP_JAR_URL`) as long as a tip unlocks nothing; other income needs a Monthly Pass.
- Take-down requests within 14 days; stored data deleted within 30 days if permission ends:
  `lastintel_readings`, history rows with `source = 'lastintel'`, and marked external alliances.
