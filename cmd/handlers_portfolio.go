package main

import (
	"errors"

	"continuum/internal/portfolio"
)

const portfolioUsage = "Usage: ctx portfolio [--compact]"

func parsePortfolioArgs(args []string) (compact bool, err error) {
	for _, arg := range args {
		if arg == "--compact" {
			compact = true
			continue
		}
		return false, errors.New(portfolioUsage)
	}
	return compact, nil
}

func handlePortfolio(args []string) {
	compact, err := parsePortfolioArgs(args)
	if err != nil {
		dieUsage(err.Error())
	}
	p, err := portfolio.Collect()
	if err != nil {
		die(err)
	}
	if compact {
		printlnSafe(portfolio.RenderCompact(p))
		return
	}
	printlnSafe(portfolio.Render(p))
}
