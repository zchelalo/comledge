package domain

type ArticleCollection string

const (
	ArticleCollectionAll         ArticleCollection = ""
	ArticleCollectionOwned       ArticleCollection = "owned"
	ArticleCollectionContinue    ArticleCollection = "continue"
	ArticleCollectionContributed ArticleCollection = "contributed"
)

func ParseArticleCollection(value string) (ArticleCollection, bool) {
	collection := ArticleCollection(value)
	switch collection {
	case ArticleCollectionAll, ArticleCollectionOwned, ArticleCollectionContinue, ArticleCollectionContributed:
		return collection, true
	default:
		return "", false
	}
}

func (collection ArticleCollection) String() string { return string(collection) }
