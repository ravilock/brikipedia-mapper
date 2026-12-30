# What is the expected outcome of this project

As we know, the purpose of project this project is to produce a video for You Tube.
So here is the list of outcomes that I pretend to achieve with the data that we are collecting.

## Visualizing the Network of Articles

I want to create an image or an interactive visualization of the network of articles. The idea is to have some features on this visualization:

1. Colors and layout - the colors and the layout of the graph should be used to describe the communities of articles. You can see the definition of communities below. The idea is to have a clear visual representation of the communities of articles.
2. Size - Each node (article) is a circle in the visualization. The size of the circle should be proportional to the number of links that article has. The more links an article has, the bigger the circle should be.
3. Links - the links between the articles should be represented by lines connecting the circles. The thickness of the line should be proportional to the number of links between the two articles. The more links between two articles, the thicker the line should be.

Each feature can be turned on and off, so that we can have different visualizations of the network of articles.

## Grouping Articles By Communities

Not by categories alone, but by Communities.

What is a community?
A community is a group of nodes (in this case, articles) that are more tightly linked to each other than to the rest of the network. In other words, articles that are more related to each other than to other articles.

The idea is to find/detect these communities by grouping similar articles together. In theory: Articles which are more closely linked to each other should also have more similar content.

In order to test the theory above, we can gather the most common categories within each of the articles in a given community, and then find the most common categories within that community. If the theory is correct, we should find that the articles within a community share more categories with each other than with articles outside of that community.

We can later then use this list of communities to try to extrapolate what a given community is about. We later do that for each community.

## Article Citation Count - Popularity

Lets find out how many citations each articles has. The idea is to find out which articles are more popular than others. We can use this information to create a ranking of articles based on their popularity. Also, we are going to use this to try to isolate a particular article and visualize the other articles that cite it. This will give us a better understanding of how articles are related to each other.

## Links

Links are simply citations between articles. The idea is to find out how many links each article has, and then use this information to create a ranking of articles based on their number of links. Also, we are going to use this to try to isolate a particular article and visualize the citations it has. This will give us a better understanding of how articles are related to each other.

## The inspiration for this project

Wikipedia Race/Wikipedia Game - is a game where you have to navigate from one Wikipedia article to another by clicking on links within the articles. The goal is to reach the target article in the fewest number of clicks possible. This game is a great way to explore the connections between different articles and learn about new topics.

### Does a path of links exists from every article to every other article?

Lets try to answer that question and analyze.

Is there orphan articles? Articles that are not linked to any other articles. If there are orphan articles, we can try to find out why they are orphaned and if they can be linked to other articles. What is the number of orphan articles? What is the percentage of orphan articles in relation to the total number of articles?

Is there dead ends? Articles that are linked to other articles, but do not link to any other articles. If there are dead ends, we can try to find out why they are dead ends and if they can be linked to other articles. What is the number of dead ends? What is the percentage of dead ends in relation to the total number of articles?

Is there orphan dead end articles? Articles that are not linked to any other articles and do not link to any other articles. If there are orphan dead end articles, we can try to find out why they are orphaned and dead ends and if they can be linked to other articles. What is the number of orphan dead end articles? What is the percentage of orphan dead end articles in relation to the total number of articles?
- Is there an orphan dead end articles that have only a redirect link to itself?

Is there orphan communities? Communities that are not linked to any other communities. If there are orphan communities, we can try to find out why they are orphaned and if they can be linked to other communities. How big is these orphan communities? What is the percentage of orphan communities in relation to the total number of communities?

Is there dead end communities? Communities that are linked to other communities, but do not link to any other communities. If there are dead end communities, we can try to find out why they are dead ends and if they can be linked to other communities. How big is these dead end communities? What is the percentage of dead end communities in relation to the total number of communities?

### 6 Degrees of Separation

The 6 degrees of separation is a theory that states that any two people on Earth are six or fewer social connections away from each other. In other words, a chain of "a friend of a friend" statements can be made to connect any two people in a maximum of six steps.

Could the same idea be applied to articles in Wikipedia? Excluding orphan articles, could we find a path of links from any article to any other article in a maximum of six steps? If so, what is the average number of steps it takes to get from one article to another? What is the maximum number of steps it takes to get from one article to another? What is the minimum number of steps it takes to get from one article to another?

Lets pick some articles or one article and try to make a visualization of the other articles by degrees of separation.
We remove color, size and links from the visualization but leave the positions of the articles in the visualization. Then, the idea is for each degree of separation, we can create a new visualization of the articles that are linked to the original article. We can then repeat this process for each degree of separation until we reach the maximum number of degrees of separation. Each degree with different colors, so that we can see how the articles are related to each other by degrees of separation.

We could do this while counting the amount of articles for each degree of separation. And do this for a good number of articles as sample.
With these numbers, we can try to create a plot of the number of articles by degrees of separation. We can then try to find a pattern in the plot and see if we can extrapolate it to the entire network of articles.
