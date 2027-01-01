# How can the video show the first six clicks of a Wikipedia Race?

Type: prototype
Labels: wayfinder:prototype
Status: claimed
Assignee: raylok

## Question

Can viewers follow Articles lighting up by shortest directed Link distance if the dots stay in place? Can they distinguish the number newly reached at each step from the number reached so far?

Use one starting Article and the local snapshot. Show a small selection of Articles on screen so that viewers can read their names. Label the scope of any counts.

## Prototype

Open [Corrida da Wikipédia](../wikipedia-race-prototype.html) in a browser. Step forward, jump to a click, or play the sequence. The dots stay in place. A dot keeps the color of the first click that reached its Article. The counts include Articles beyond the selection on screen.

The [query](../race-query.go) reads the snapshot CSV files and follows outgoing `LINKS_TO` relationships. It excludes Redirects and Disambiguation Pages at both ends of a Link. It counts a destination only at its shortest distance from the starting Article. The cumulative count includes the starting Article as click zero.

Run the query from the repo root.

```sh
go run .scratch/ptwiki-video/race-query.go
```

Use `-seed` to change the starting Article. Use `-show` to choose the example titles and `-csv` to use a different export directory. Titles use underscores. To refresh the prototype for the same starting Article and selection, replace the JSON in the HTML element with ID `snapshot` with the new query output.

The prototype uses one starting Article. [What can the video claim about reachability in six clicks?](04-six-click-claims.md) covers how to assess the broader question.

## Comments

From Paço do Frevo, the query found 135 Articles at one click, 9,962 at two, 299,846 at three, 507,367 at four, 167,878 at five, and 31,425 at six. That is 1,016,614 of the 1,158,926 eligible Articles, including the starting Article.

The prototype is ready for the video producer to review. The decision stays open until the producer sees whether the sequence reads clearly.
