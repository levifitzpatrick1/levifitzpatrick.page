package markdown

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"sort"
	"strings"

	"github.com/levifitzpatrick1/levifitzpatrick.page/internal/utils"
	"gopkg.in/yaml.v3"
)

func LoadPosts(fsys fs.FS, logger *log.Logger) ([]utils.Post, error) {
	var posts []utils.Post

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			content, err := fs.ReadFile(fsys, path)
			if err != nil {
				return fmt.Errorf("Failed to read md format in %s: %w", path, err)
			}

			parts := bytes.SplitN(content, []byte("---"), 3)
			if len(parts) < 3 {
				return fmt.Errorf("Invalid md format in %s: missing header", path)
			}

			var tmpPost utils.TempPost
			var post utils.Post
			if err := yaml.Unmarshal(parts[1], &tmpPost); err != nil {
				return fmt.Errorf("Failed to parse header in %s: %w", path, err)
			}
			post.Title = tmpPost.Title
			post.Blurb = tmpPost.Blurb
			post.Slug = tmpPost.Slug
			post.CreateDate = tmpPost.CreateDate
			post.ModifyDate = tmpPost.ModifyDate
			post.Content = string(parts[2])

			post.GetTags(tmpPost.Tags)

			rendered, err := RenderHTML(post.Content)
			if err != nil {
				return fmt.Errorf("Failed to render html in %s: %w", path, err)
			}
			post.HTMLContent = template.HTML(rendered)

			posts = append(posts, post)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].ModifyDate.After(posts[j].ModifyDate)
	})

	return posts, nil
}
