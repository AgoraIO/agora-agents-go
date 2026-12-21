---
sidebar_position: 7
title: Pagination
description: Iterate over paginated list endpoints.
---

# Pagination

The list methods on `client.Agents`, `client.Sessions`, `client.Secrets`, `client.Numbers` and `client.Campaigns` return one page at a time. Pass `NextCursor` back to get the next page:

```go
cursor := ""
for {
    page, err := client.Agents.List(ctx, platform.ListOptions{Limit: 100, Cursor: cursor})
    if err != nil {
        return err
    }
    for _, agent := range page.Body.Data.List {
        fmt.Println(agent.AgentID, agent.AgentName)
    }
    if !page.Body.HasMore || page.Body.NextCursor == nil || *page.Body.NextCursor == "" {
        break
    }
    cursor = *page.Body.NextCursor
}
```

Pages hold 50 items by default and 200 at most. `Data.Count` is the number of items on the page, not the total. `Sessions.List` returns running sessions unless you set `Status` or `Statuses`.
