set tabstop=4
set softtabstop=4 
set shiftwidth=4
set expandtab
set number	
set nocompatible 
set hlsearch 
set incsearch 
set noerrorbells
set termguicolors 
set nowrap
filetype plugin indent on
colo 1

" download vim-plug if missing
if empty(glob("${XDG_CONFIG_HOME:-$HOME/.local/share}"))
  silent! execute '!curl --create-dirs -fsSLo ${XDG_CONFIG_HOME:-$HOME/.local/share} https://raw.github.com/junegunn/vim-plug/master/plug.vim'
  autocmd VimEnter * silent! PlugInstall
endif

" Plugins will be downloaded under the specified directory.
call plug#begin()
        Plug 'christoomey/vim-conflicted'
        Plug 'tpope/vim-sensible'
		Plug 'https://github.com/scrooloose/nerdtree'
		Plug 'statico/vim-javascript-sql'
        Plug 'AndrewRadev/splitjoin.vim'
        "Plug 'SirVer/ultisnips'
        "Plug 'ctrlpvim/ctrlp.vim'
        Plug 'leafgarland/typescript-vim'
        Plug 'peitalin/vim-jsx-typescript'
        Plug 'elixir-editors/vim-elixir'
        Plug 'tomlion/vim-solidity'
        Plug 'mrk21/yaml-vim'
        Plug 'nvim-lua/plenary.nvim'
        Plug 'nvim-telescope/telescope.nvim', {'tag': 'v0.1.9'}
        Plug 'nvim-treesitter/nvim-treesitter', {'do': ':TSUpdate'}
        Plug 'neovim/nvim-lspconfig'
        Plug 'slugbyte/lackluster.nvim'
        Plug 'hashivim/vim-terraform'
        Plug 'tpope/vim-fugitive'
        Plug 'tpope/vim-rhubarb'
        Plug 'ray-x/go.nvim'
        Plug 'ray-x/guihua.lua'
        Plug 'iamcco/markdown-preview.nvim', { 'do': { -> mkdp#util#install() }, 'for': ['markdown', 'vim-plug']}
call plug#end()

inoremap <CR> <CR>

" set filetypes as typescriptreact
autocmd BufNewFile,BufRead *.tsx,*.jsx set filetype=typescriptreact
autocmd FileType yaml setlocal ts=2 sts=2 sw=2 expandtab
autocmd FileType markdown setlocal spell wrap linebreak
autocmd FileType text setlocal wrap linebreak
autocmd FileType elixir setlocal omnifunc=lsp#complete

"let g:go_play_browser_command = 'firefox %URL% &'
"let g:go_jump_to_error = 0
"let g:go_fmt_autosave = 1
"let g:go_fmt_command = \"goimports\"
"let g:go_metalinter_command='golangci-lint run'
"let g:go_template_autocreate = 1
"let g:go_template_use_pkg = 1
"let g:go_list_autoclose = 1 
"let g:go_textobj_include_function_doc = 1
"let g:go_auto_sameids = 0
"let g:go_highlight_function_calls = 0
"let g:go_highlight_extra_types = 1
"let g:go_highlight_operators = 1
"let g:go_auto_type_info = 0
"let g:go_highlight_format_strings = 1


" au filetype go inoremap <buffer> . .<C-x><C-o>
"autocmd FileType go nmap <leader>b <Plug>(go-build)
"autocmd FileType go nmap <leader>r <Plug>(go-run)
"autocmd FileType go nmap <leader>t <Plug>(go-test)
"autocmd FileType go nmap <leader>l <Plug>:GoMetaLinter
"autocmd FileType go nmap <leader>f <Plug>:GoFmt

map <leader>n :bnext<CR>
map <leader>p :bprevious<CR>
map <leader>d :bdelete<CR>

"  :AV open test file in vsp 
"autocmd Filetype go command! -bang AV call go#alternate#Switch(<bang>0, 'vsplit')
" :AS open test file in sp
"autocmd Filetype go command! -bang AS call go#alternate#Switch(<bang>0, 'split')

lua << EOF
    -- Install parsers (async, runs on startup)
    require('nvim-treesitter').install { 'go', 'markdown', 'vimdoc', 'vim', 'lua', 'javascript', 'typescript', 'html', 'css' }

    -- Configure Telescope to exclude _test.go files in live_grep
    require('telescope').setup({
      pickers = {
        live_grep = {
          glob_pattern = "!*_test.go"
        }
      }
    })

    -- Telescope keybindings
    vim.keymap.set('n', '<leader>ff', '<cmd>Telescope find_files<CR>', { noremap = true, silent = true })
    vim.keymap.set('n', '<leader>g', '<cmd>Telescope live_grep<CR>', { noremap = true, silent = true })
    vim.keymap.set('n', '<leader>fg', '<cmd>Telescope git_files<CR>', { noremap = true, silent = true })
    -- Grep within test files only
    vim.keymap.set('n', '<leader>ft', function()
      require('telescope.builtin').live_grep({
        prompt_title = "Grep Test Files",
        glob_pattern = {'*_test.go', '*.test.{js,ts,jsx,tsx}', '*.spec.{js,ts,jsx,tsx}', 'test_*.py', '*_test.py'}
      })
    end, { noremap = true, silent = true })

    -- Enable treesitter highlighting for these filetypes
    vim.api.nvim_create_autocmd('FileType', {
      pattern = { 'go', 'markdown', 'vim', 'lua', 'javascript', 'typescript', 'html', 'css' },
      callback = function() vim.treesitter.start() end,
    })

    -- LSP keymaps on attach
    vim.api.nvim_create_autocmd('LspAttach', {
      callback = function(args)
        local opts = { noremap = true, silent = true, buffer = args.buf }
        vim.keymap.set('n', 'gd', vim.lsp.buf.definition, opts)
        vim.keymap.set('n', 'K', vim.lsp.buf.hover, opts)
        vim.keymap.set('n', '<leader>rf', function()
          vim.lsp.buf.references(nil, {
            on_list = function(options)
              vim.fn.setloclist(0, {}, ' ', options)
              vim.cmd('lopen')
            end
          })
        end, opts)
        vim.keymap.set('n', '<leader>i', vim.lsp.buf.implementation, opts)
        vim.keymap.set('n', '<leader>dc', vim.lsp.buf.declaration, opts)
      end,
    })

    -- Configure gopls using native vim.lsp.config (Neovim 0.11+)
    vim.lsp.config.gopls = {
      cmd = { 'gopls' },
      filetypes = { 'go', 'gomod', 'gowork', 'gotmpl' },
      root_markers = { 'go.work', 'go.mod', '.git' },
      settings = {
        gopls = {
          gofumpt = true,
          completeUnimported = true,
          staticcheck = true,
          expandWorkspaceToModule = true,
          analyses = {
            unusedparams = true,
            shadow = true,
          },
        },
      },
    }
    vim.lsp.enable('gopls')

    require('go').setup({
      lsp_codelens = true,
      gocoverage_sign = "+",
      build_tags = "selectTest,isolatedTest"
    })

    vim.lsp.enable({ 'terraformls', 'tflint' })

     -- Location list navigation (global)
     vim.keymap.set('n', '<C-n>', ':lnext<CR>', { noremap = true, silent = true })
     vim.keymap.set('n', '<C-m>', ':lprevious<CR>', { noremap = true, silent = true })
     vim.keymap.set('n', '<C-c>', ':lclose<CR>', { noremap = true, silent = true })

    vim.api.nvim_create_autocmd("FileType", {
      pattern = "go", 
      callback = function()
        local opts = { noremap = true, silent = false}
        vim.keymap.set('n', '<leader>l', function() vim.diagnostic.setloclist({open = true}) end, { desc = "Diagnostics to Loclist" })
        vim.keymap.set('n', '<leader>t', ":GoTestFile<CR>", opts)
        vim.keymap.set('n', '<leader>tc', ":GoCoverage<CR>", opts)
        vim.keymap.set('n', '<leader>a', ":GoAlt! <CR>", opts) -- Go to test file
      end
    })

     local format_sync_grp = vim.api.nvim_create_augroup("GoFormat", {})
       vim.api.nvim_create_autocmd("BufWritePre", {
         pattern = "*.go",
         callback = function()
          require('go.format').goimports()
         end,
         group = format_sync_grp,
       })


    vim.diagnostic.config({
     virtual_text = false, 
    })

    vim.keymap.set("n", "f", vim.diagnostic.open_float, { noremap = true, silent = true, desc = "Show diagnostics" })

    -- vim.api.nvim_create_autocmd("CursorHold", {
    --      group = vim.api.nvim_create_augroup("LspDiagnostics", { clear = true }),
    --       callback = function()
    --         -- Only open float if there are diagnostics at the current line
    --          if not vim.tbl_isempty(vim.diagnostic.get(0, { lnum = vim.api.nvim_win_get_cursor(0)[1] - 1 })) then
    --               vim.diagnostic.open_float(nil, { focusable = false })
    --          end
    --      end,
    --    }
    --  )
      vim.api.nvim_create_autocmd('DiagnosticChanged', {
       group = vim.api.nvim_create_augroup('GoDiagnosticsLoclist', { clear = true }),
       pattern = '*.go',
       callback = function(args)
         vim.fn.setloclist(0, {}, ' ', {
           title = 'Go Diagnostics',
           items = vim.diagnostic.get(args.buf, { severity = { min = vim.diagnostic.severity.WARN } })
         })
       end,
    })

    vim.api.nvim_create_autocmd('FileType', { 
        pattern = {'tf'}, 
        callback = function(ev) 
          vim.cmd([[let g:terraform_fmt_on_save=1]])
          vim.cmd([[let g:terraform_align=1]])
          vim.keymap.set("n", "<leader>ti", ":!terraform init<CR>")
          vim.keymap.set("n", "<leader>tv", ":!terraform validate<CR>")
          vim.keymap.set("n", "<leader>tp", ":!terraform plan<CR>")
          vim.keymap.set("n", "<leader>taa", ":!terraform apply -auto-approve<CR>")
        end, 
        }
    )
    vim.opt.updatetime = 1000

    -- let g:copilot_no_tab_map = v:true
    -- let g:copilot_enabled = v:false 
    -- imap <C-J> <Plug>(copilot-suggest)
    -- "imap <silent><script><expr> <Tab> copilot#Accept("")
    -- imap <silent><script><expr> <C-n> copilot#Next()
    -- imap <silent><script><expr> <C-m> copilot#Previous()

    vim.api.nvim_create_autocmd('FileType', {
      pattern = 'graphql',
      callback = function(ev)
        vim.lsp.start({
          name = 'apollo-language-server',
          -- If you're using a profile, you can append `'--profile', 'default'`
          -- to this list (substitute `default` for your profile name)
          cmd = {'rover', 'lsp', '--supergraph-config', 'supergraph.yaml'},
          -- Set the "root directory" to the parent directory of the file in the
          -- current buffer (`ev.buf`) that contains a `supergraph.yaml` file.
          root_dir = vim.fs.root(ev.buf, {'supergraph.yaml'}),
        })
    end,
    })

    -- splash screen
vim.api.nvim_create_autocmd("VimEnter", {
    callback = function()
        -- skip when opening files, git commits, or restoring sessions
        if vim.fn.argc() ~= 0 or vim.fn.bufnr("$") ~= 1 then
            return
        end

        vim.cmd("hide enew")
        vim.opt_local.buftype = "nofile"
        vim.opt_local.bufhidden = "wipe"
        vim.opt_local.wrap = false
        vim.opt_local.list = false
        vim.opt_local.number = false
        vim.opt_local.relativenumber = false
        vim.opt_local.foldenable = false

        local art = [[

                                       $
                                    $$$$$$$
                                 $$$$$$$$$$$$$
                              $$$$$$$$$$$$$$$$$$$
                           $$$$$$$$$$$$$$$$$$$$$$$$$
                        $$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$
                     $$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$
                        $$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$
                           $$$$$$$$$$$$$$$$$$$$$$$$$
                              $$$$$$$$$$$$$$$$$$$
                                 $$$$$$$$$$$$$
                                    $$$$$$$
                                       $



               $                                               $
            $$$$$$$                                         $$$$$$$
         $$$$$$$$$$$$$                                  $$$$$$$$$$$$$$
      $$$$$$$$$$$$$$$$$$$                           $$$$$$$$$$$$$$$$$$$$$  
   $$$$$$$$$$$$$$$$$$$$$$$$$                       $$$$$$$$$$$$$$$$$$$$$$$$$   
$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$        $        $$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$
   $$$$$$$$$$$$$$$$$$$$$$$$$        $$$$$$$        $$$$$$$$$$$$$$$$$$$$$$$$$
      $$$$$$$$$$$$$$$$$$$        $$$$$$$$$$$$$        $$$$$$$$$$$$$$$$$$$
         $$$$$$$$$$$$$        $$$$$$$$$$$$$$$$$$$        $$$$$$$$$$$$$
            $$$$$$$        $$$$$$$$$$$$$$$$$$$$$$$$$        $$$$$$$
               $        $$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$        $
                     $$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$
                        $$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$
                           $$$$$$$$$$$$$$$$$$$$$$$$$
                              $$$$$$$$$$$$$$$$$$$
                                 $$$$$$$$$$$$$
                                    $$$$$$$
                                       $

        ]]

        local content = vim.split(art, "\n")
        local art_lines = #content

        -- measure art width for aligning info below
        local art_width = 0
        for _, line in ipairs(content) do
            local w = vim.fn.strdisplaywidth(line)
            if w > art_width then art_width = w end
        end

        -- version + datetime spanning art width
        local ver = vim.version()
        local version_str = string.format("NVIM v%d.%d.%d", ver.major, ver.minor, ver.patch)
        local date_str = tostring(os.date("%a %b %d %Y  %H:%M"))
        local gap = math.max(1, art_width - #version_str - #date_str)
        table.insert(content, "")
        table.insert(content, version_str .. string.rep(" ", gap) .. date_str)

        -- recent files
        local oldfiles = vim.v.oldfiles
        if #oldfiles > 0 then
            table.insert(content, "")
            table.insert(content, "  Recent Files")
            table.insert(content, "  " .. string.rep("─", art_width - 2))
            local max_path = art_width - 5
            for i = 1, math.min(8, #oldfiles) do
                local f = (oldfiles[i] or ""):gsub(vim.env.HOME or "", "~")
                if #f > max_path then f = "..." .. f:sub(-(max_path - 3)) end
                table.insert(content, string.format("  %d  %s", i, f))
            end
        end

        local sw, sh = vim.api.nvim_win_get_width(0), vim.api.nvim_win_get_height(0)
        local top_pad = math.max(0, math.floor((sh - #content) / 2))
        local max_width = 0
        for _, line in ipairs(content) do
            local w = vim.fn.strdisplaywidth(line)
            if w > max_width then max_width = w end
        end
        local left_pad = string.rep(" ", math.max(0, math.floor((sw - max_width) / 2)))

        local lines = {}
        for _ = 1, top_pad do
            lines[#lines + 1] = ""
        end
        for _, line in ipairs(content) do
            lines[#lines + 1] = left_pad .. line
        end

        vim.api.nvim_buf_set_lines(0, 0, -1, false, lines)

        for i = top_pad, top_pad + art_lines - 1 do
            vim.api.nvim_buf_add_highlight(0, -1, "Title", i, 0, -1)
        end
        for i = top_pad + art_lines, top_pad + #content - 1 do
            vim.api.nvim_buf_add_highlight(0, -1, "Comment", i, 0, -1)
        end

        vim.cmd("redraw")

        -- dismiss splash screen; 1-8 opens the corresponding recent file
        local raw = vim.fn.getchar()
        local ch = type(raw) == "number" and vim.fn.nr2char(raw) or tostring(raw)
        local idx = tonumber(ch)

        if idx and idx >= 1 and idx <= math.min(8, #oldfiles) then
            vim.schedule(function()
                vim.cmd("edit " .. vim.fn.fnameescape(oldfiles[idx]))
            end)
        else
            vim.cmd("silent! enew")
            vim.api.nvim_feedkeys("\x1B", "n", false) -- <ESC>
            vim.api.nvim_input(ch)
        end
    end,
})

EOF
