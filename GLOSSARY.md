# Brikipedia Mapper

Crawls the Brazilian Portuguese Wikipedia (pt.wikipedia.org) and builds a graph map of it, used to discover curiosities about Brazil for video production.

## Language

**Article**:
An encyclopedia page in the main namespace of the Brazilian Portuguese Wikipedia. The primary node of the graph.
_Avoid_: page, entry, post

**Category**:
A Wikipedia page that groups **Articles** under a shared topic. The only other node type in the graph.
_Avoid_: tag, topic, group

**Link**:
A wikilink from an **Article** body pointing to another page. Represented as a directed edge between nodes.
_Avoid_: hyperlink, reference

**Redirect**:
A page whose title forwards to a different **Article**. Kept as a directed edge rather than merged away; inclusion is toggleable.
_Avoid_: alias, forward

**Excerpt**:
The first paragraph of an **Article**, stored as a property on the node to support narration for curiosity videos.
_Avoid_: summary, abstract, intro

**Disambiguation Page**:
An **Article** that lists other **Articles** with similar names. Kept as a flagged **Article** node and excluded by default in queries.
_Avoid_: disambig, dab page, hatnote

**Main namespace**:
The namespace of encyclopedia **Articles** (namespace 0). The crawl scope: everything outside it is out of scope.
_Avoid_: article space, wiki

**Curiosity**:
A surprising connection between Brazilian topics, discovered by querying the graph, used as content for videos. The end product this graph exists to serve.
_Avoid_: fact, insight, trivia