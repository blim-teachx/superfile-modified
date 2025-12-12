package internal

import (
	"os"
	"strings"

	"github.com/yorukot/superfile/src/internal/utils"
)

// returnTreeElement returns a list of elements for the tree view.
// It recursively fetches elements for expanded directories.
func returnTreeElement(location string, displayDotFile bool, sortOptions sortOptionsModelData, expanded map[string]bool, maxDepth int) []element {
	return generateTreeElements(location, displayDotFile, sortOptions, expanded, maxDepth, 0, "")
}

func generateTreeElements(location string, displayDotFile bool, sortOptions sortOptionsModelData, expanded map[string]bool, maxDepth int, currentDepth int, prefix string) []element {
	// Read directory
	dirEntries, err := os.ReadDir(location)
	if err != nil {
		// If we can't read the directory, just return empty
		return nil
	}

	// Filter dotfiles
	dirEntries = utils.FilterFunc(dirEntries, func(e os.DirEntry) bool {
		// Entries not needed to be considered
		_, err := e.Info()
		return err != nil || (strings.HasPrefix(e.Name(), ".") && !displayDotFile)
	})

	// Sort entries
	// We need to convert os.DirEntry to element temporarily to use the existing sort logic, 
	// OR just duplicate the sort logic / use a helper.
	// sortFileElement takes []os.DirEntry, so we can use it.
	// But sortFileElement returns []element.
	sortedElements := sortFileElement(sortOptions, dirEntries, location)

	var result []element

	for i, el := range sortedElements {
		isLast := i == len(sortedElements)-1
		
		// Determine branch connector
		connector := "├─ "
		if isLast {
			connector = "└─ "
		}
		
		// Set prefix for the current element
		el.depth = currentDepth
		el.prefix = prefix + connector
		
		result = append(result, el)

		// Check if it's a directory and expanded
		if el.directory && expanded[el.location] && currentDepth < maxDepth {
			childPrefix := prefix
			if isLast {
				childPrefix += "   "
			} else {
				childPrefix += "│  "
			}
			
			children := generateTreeElements(el.location, displayDotFile, sortOptions, expanded, maxDepth, currentDepth+1, childPrefix)
			result = append(result, children...)
		}
	}

	return result
}

func (m *model) toggleTreeView() {
	panel := &m.fileModel.filePanels[m.filePanelFocusIndex]
	panel.treeView = !panel.treeView
	m.getFilePanelItems()
}

func (m *model) treeExpandCurrent() {
	panel := &m.fileModel.filePanels[m.filePanelFocusIndex]
	if len(panel.element) == 0 {
		return
	}
	if panel.cursor >= len(panel.element) {
		return
	}
	item := panel.element[panel.cursor]
	if item.directory {
		panel.treeExpanded[item.location] = true
		m.getFilePanelItems()
	}
}

func (m *model) treeCollapseCurrent() {
	panel := &m.fileModel.filePanels[m.filePanelFocusIndex]
	if len(panel.element) == 0 {
		return
	}
	if panel.cursor >= len(panel.element) {
		return
	}
	item := panel.element[panel.cursor]
	if item.directory {
		delete(panel.treeExpanded, item.location)
		m.getFilePanelItems()
	}
}

func (m *model) treeExpandAll() {
	panel := &m.fileModel.filePanels[m.filePanelFocusIndex]
	for _, el := range panel.element {
		if el.directory {
			panel.treeExpanded[el.location] = true
		}
	}
	m.getFilePanelItems()
}

func (m *model) treeCollapseAll() {
	panel := &m.fileModel.filePanels[m.filePanelFocusIndex]
	panel.treeExpanded = make(map[string]bool)
	m.getFilePanelItems()
}

func (m *model) treeIncreaseDepth() {
	panel := &m.fileModel.filePanels[m.filePanelFocusIndex]
	panel.treeMaxDepth++
	m.getFilePanelItems()
}

func (m *model) treeDecreaseDepth() {
	panel := &m.fileModel.filePanels[m.filePanelFocusIndex]
	if panel.treeMaxDepth > 1 {
		panel.treeMaxDepth--
		m.getFilePanelItems()
	}
}
